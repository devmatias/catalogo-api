## Context

`build-catalogo-api` já entregou auth (JWT/RBAC, usuários no Postgres) e produtos (repository/service/handler, cache-aside no Redis, publicação de evento no RabbitMQ). Esta change adiciona três domínios novos que, juntos, introduzem dois conceitos de Go/infra ainda não usados no projeto: **transações SQL** (`database/sql`'s `Tx`, necessárias porque criar um pedido precisa ser tudo-ou-nada) e **consumo de mensagens** do RabbitMQ (até agora só publicamos).

## Goals / Non-Goals

**Goals:**
- `estoque`: controle de quantidade por produto, nunca negativa, com histórico implícito via ajustes (não via um log de movimentações — isso é non-goal).
- `notificacoes`: primeiro consumidor RabbitMQ do projeto, com fila durável própria, e listagem por usuário.
- `pedidos`: criação atômica (pedido + itens + baixa de estoque) e publicação de `pedido.criado`.

**Non-Goals:**
- Cancelamento de pedido, pagamento, ou qualquer transição de status além da criação.
- Histórico/auditoria de movimentações de estoque (log de cada ajuste) — só o saldo atual é mantido.
- Graceful shutdown do consumidor RabbitMQ (`context` cancelation, `SIGTERM` handling) — o consumidor roda numa goroutine simples, sem desligamento coordenado. Aceitável para este projeto de estudo.
- Padrão transactional outbox para garantir publicação de evento mesmo se o RabbitMQ estiver fora — mesma simplificação já assumida em `produtos.Service.Criar`.

## Decisions

### 1. Convenção de envelope de evento: `evento` + `usuario_id` no nível raiz
Hoje `produto.criado` é publicado como `{"evento": "produto.criado", "produto": {...}}` (sem destinatário). Para que o consumidor de `notificacoes` saiba decidir "isso tem dono?" sem conhecer o formato de cada evento, a convenção passa a ser: **todo evento inclui `evento` (string) no nível raiz; eventos com destinatário também incluem `usuario_id` (int) no nível raiz**, ao lado do payload específico do domínio (ex.: `"pedido": {...}`).

O consumidor faz `json.Unmarshal` num struct mínimo:
```go
type envelopeRecebido struct {
    Evento    string `json:"evento"`
    UsuarioID int    `json:"usuario_id"`
}
```
O Go ignora campos do JSON que o struct não declara (`produto`, `pedido`, etc.) — então o consumidor nunca precisa conhecer o formato completo de cada evento, só esses dois campos. `UsuarioID == 0` (nunca um id válido, já que `usuarios.id` é `SERIAL` começando em 1) significa "sem destinatário" → mensagem é confirmada (ack) e descartada sem persistir.

**Alternativa considerada**: um campo `destinatarios []int` para notificação em massa. Rejeitada por não ter caso de uso nesta change (YAGNI) — pode ser adicionada depois sem quebrar o formato atual.

### 2. Baixa de estoque via upsert + CHECK constraint, não leitura-decisão-escrita
Mesmo raciocínio já aplicado em `produtos.Repository` (tarefa 2.1 de `build-catalogo-api`) pra evitar race conditions: em vez de `SELECT quantidade` seguido de um `UPDATE` separado (que tem uma janela de corrida entre duas requisições concorrentes), o ajuste de estoque é um único `INSERT ... ON CONFLICT (produto_id) DO UPDATE SET quantidade = estoque.quantidade + $delta`, e a tabela tem `CHECK (quantidade >= 0)`. Se o ajuste resultaria em quantidade negativa, o Postgres rejeita com o código SQLSTATE `23514` (`check_violation`) — o repository traduz esse código pra `ErrEstoqueInsuficiente`, reaproveitando o mesmo padrão de tradução de erro (`errors.As` contra `*pgconn.PgError`) já usado pra SKU duplicado.

Essa mesma regra cobre os dois casos (produto nunca teve estoque vs. produto já tem estoque): o `ON CONFLICT DO UPDATE` cria a linha na primeira vez e soma nas vezes seguintes; o `CHECK` garante que nenhum dos dois caminhos deixa `quantidade` negativa.

### 3. Pedido é uma transação SQL (`*sql.Tx`), não chamadas separadas
Criar um pedido precisa ser tudo-ou-nada: se o item 3 de 5 não tem estoque, os itens 1 e 2 não podem ter sido debitados. `pedidos.Repository.Criar` abre uma `*sql.Tx` (`db.BeginTx`), insere a linha de `pedidos`, e para cada item: faz o upsert de estoque (mesmo SQL do item 2, mas rodando dentro da transação) e insere a linha de `itens_pedido`. Se qualquer passo falhar (inclusive `23514` de um item sem estoque), a transação é desfeita (`tx.Rollback()`) e nada é persistido; se todos os itens passarem, `tx.Commit()`.

**Trade-off aceito**: o SQL de upsert de estoque fica duplicado entre `estoque.Repository` (usado pelo endpoint administrativo de ajuste) e `pedidos.Repository` (usado dentro da transação do pedido), em vez de uma interface compartilhada `*sql.DB`/`*sql.Tx` única. Uma interface genérica (`type executor interface { QueryRowContext(...) *sql.Row }`, satisfeita por ambos os tipos) resolveria a duplicação, mas introduz mais um conceito novo de Go na mesma leva que já traz transações e consumo de mensagens — prefiro manter a duplicação (são ~5 linhas de SQL) e introduzir a interface compartilhada depois, se surgir um terceiro caso de uso.

### 4. `pedidos.Repository` lê o preço do produto na hora, sem chamar `produtos.Repository`
Pra montar `itens_pedido.preco_unitario` (o preço precisa ser o de *no momento da compra*, não uma referência viva ao preço atual do produto — senão um pedido antigo mudaria de valor se o produto fosse repreçado depois), `pedidos.Repository` faz seu próprio `SELECT preco FROM produtos WHERE id = $1` dentro da transação, em vez de chamar `produtos.Repository.BuscarPorID` (que pertence a outro pacote e não aceita uma `*sql.Tx`). `sql.ErrNoRows` aqui vira `pedidos.ErrProdutoNaoEncontrado` (sentinela própria do pacote `pedidos`, não reaproveitando `produtos.ErrNaoEncontrado` — evita acoplar os dois pacotes por um tipo de erro).

### 5. Consumidor roda como goroutine iniciada no `main.go`, com ack manual
`notificacoes.Consumidor` abre um canal AMQP próprio, declara uma fila durável, vincula (`QueueBind`) ao exchange `catalogo-eventos` já existente, e consome com `autoAck=false`. Cada mensagem só é confirmada (`Ack`) depois de processada com sucesso (persistida ou descartada por não ter destinatário); se a persistência falhar, a mensagem é rejeitada com reentrega (`Nack` com `requeue=true`) — então uma falha temporária no Postgres não perde a notificação, só atrasa. Isso reaproveita a fila durável + exchange durável já declarados, então reiniciar o serviço não perde mensagens pendentes.

### 6. Resolver `usuario_id` a partir dos claims sem alterar o JWT já emitido
Os claims do JWT (`auth.Claims`), definidos em `build-catalogo-api`, carregam apenas `Usuario` (nome) e `Role` — não o `id` numérico da tabela `usuarios`. Como `pedidos` e `notificacoes` precisam desse id (pra gravar a FK e pra filtrar "só os meus"), a opção escolhida é reaproveitar `auth.Repository.BuscarUsuario(ctx, claims.Usuario)` (já existe, usado no login) pra resolver nome → id a cada requisição autenticada desses dois domínios, em vez de alterar o formato do token já implementado e verificado. Custo aceito: uma consulta extra por requisição (por `nome`, que já é `UNIQUE` e indexado); benefício: não reabre nem revalida um código já fechado.

## Risks / Trade-offs

- **[Risco] Publicar `pedido.criado` fora da transação do Postgres** → se o commit no Postgres tiver sucesso mas o publish no RabbitMQ falhar, o pedido existe mas a notificação nunca é criada. Mitigação: mesma decisão já aceita em `produtos.Service.Criar` — log de aviso, sem desfazer o pedido (o pedido em si é o dado importante; a notificação é um "nice to have"). Um padrão transactional outbox resolveria isso de verdade, mas é non-goal.
- **[Risco] Duplicação do SQL de upsert de estoque** entre `estoque` e `pedidos` (decisão 3) → se a regra de baixa de estoque mudar, os dois lugares precisam ser atualizados manualmente. Mitigação: nenhuma automática; aceito como custo da simplicidade nesta fase.
- **[Risco] Consumidor sem graceful shutdown** → ao encerrar o processo (`Ctrl+C`), uma mensagem em processamento pode ficar sem ack e ser reentregue ao subir de novo (reprocessamento, não perda — a fila é durável). Mitigação: nenhuma nesta change; aceitável porque o consumidor é idempotente o suficiente (persistir a mesma notificação duas vezes é um incômodo, não uma inconsistência grave) para um projeto de estudo.

## Migration Plan

Três migrations novas e sequenciais, seguindo o padrão já usado (`migrations/000N_criar_<tabela>.{up,down}.sql`, aplicadas automaticamente no startup do `main.go` via `golang-migrate`):
1. `0003_criar_estoque` (depende de `produtos` já existir, por causa da FK)
2. `0004_criar_notificacoes` (depende de `usuarios` já existir)
3. `0005_criar_pedidos` (duas tabelas: `pedidos` e `itens_pedido`; depende de `usuarios` e `produtos`)

Não há dado existente pra migrar — são tabelas novas, sem necessidade de backfill.

## Open Questions

Nenhuma pendente — as decisões acima resolvem as ambiguidades identificadas durante o planejamento (envelope de evento, baixa de estoque atômica, origem do preço do item).
