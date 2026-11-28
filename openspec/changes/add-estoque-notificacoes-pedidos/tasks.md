## 1. Estoque

- [x] 1.1 Criar migration `migrations/0003_criar_estoque.{up,down}.sql`: tabela `estoque` (`produto_id` PK/FK para `produtos.id`, `quantidade` com `CHECK (quantidade >= 0)`)
- [x] 1.2 Criar `internal/estoque/model.go` com a struct `Estoque` (`ProdutoID`, `Quantidade`)
- [x] 1.3 Criar `internal/estoque/repository.go` com `Repository` (recebe `*sql.DB`) e métodos:
      - `ConsultarQuantidade(ctx, produtoID) (int, error)` — `ErrEstoqueNaoEncontrado` se não houver registro
      - `Ajustar(ctx, produtoID, delta int) (int, error)` — `INSERT ... ON CONFLICT (produto_id) DO UPDATE SET quantidade = estoque.quantidade + $delta RETURNING quantidade`; traduz SQLSTATE `23514` (`check_violation` da constraint `quantidade >= 0`) para `ErrEstoqueInsuficiente`, e `23503` (`foreign_key_violation`, produto_id inexistente) para `ErrProdutoNaoEncontrado`
- [x] 1.4 Criar `internal/estoque/handler.go` com `Handler` (recebe `Repository` diretamente — sem `Service`, já que não há cache nem evento neste domínio) e os métodos HTTP: `ConsultarQuantidade` (GET `/estoque/{produto_id}`), `Ajustar` (POST `/estoque/{produto_id}/ajustar`)
- [x] 1.5 Garantir os status codes conforme a spec: 200 (ok), 403 (sem permissão), 404 (produto ou estoque não encontrado), 409 (estoque insuficiente)

## 2. Notificações

- [x] 2.1 Criar migration `migrations/0004_criar_notificacoes.{up,down}.sql`: tabela `notificacoes` (`id` SERIAL, `usuario_id` FK para `usuarios.id`, `mensagem` TEXT, `lida` BOOLEAN default false, `criado_em` TIMESTAMPTZ default now())
- [x] 2.2 Criar `internal/notificacoes/model.go` com a struct `Notificacao`
- [x] 2.3 Criar `internal/notificacoes/repository.go` com `Repository` (recebe `*sql.DB`) e métodos `Criar(ctx, usuarioID int, mensagem string) (Notificacao, error)` e `ListarPorUsuario(ctx, usuarioID int) ([]Notificacao, error)`
- [x] 2.4 Criar `internal/notificacoes/consumer.go` com `Consumidor` (abre sua própria conexão+canal AMQP a partir da URL do RabbitMQ, e recebe `Repository`): declara uma fila durável própria, vincula (`QueueBind`) ao exchange `catalogo-eventos`, e expõe `Iniciar(ctx)` que consome em loop (`autoAck=false`) — faz unmarshal no `envelopeRecebido` mínimo (`evento`, `usuario_id`), ignora (ack, sem persistir) se `usuario_id == 0`, senão persiste via `Repository.Criar` e só então confirma (`Ack`); em erro de persistência, rejeita com reentrega (`Nack` + `requeue=true`)
- [x] 2.5 Criar `internal/notificacoes/handler.go` com `Handler` (recebe `Repository` e `*auth.Repository`, pra resolver `claims.Usuario` → `usuario_id`) e o método `Listar` (GET `/notificacoes`)
- [x] 2.6 Garantir os status codes conforme a spec: 200 (ok, lista vazia ou não)

## 3. Pedidos

- [ ] 3.1 Criar migrations `migrations/0005_criar_pedidos.{up,down}.sql`: tabelas `pedidos` (`id`, `usuario_id` FK, `status` default `'criado'`, `criado_em`) e `itens_pedido` (`id`, `pedido_id` FK, `produto_id` FK, `quantidade` com `CHECK (quantidade > 0)`, `preco_unitario`)
- [ ] 3.2 Criar `internal/pedidos/model.go` com as structs `Pedido` e `ItemPedido`
- [ ] 3.3 Criar `internal/pedidos/repository.go` com `Repository` (recebe `*sql.DB`) e `Criar(ctx, usuarioID int, itens []ItemPedidoEntrada) (Pedido, error)`: abre `db.BeginTx`, insere `pedidos`, e para cada item — busca `preco` em `produtos` (`sql.ErrNoRows` → `ErrProdutoNaoEncontrado`), faz o upsert de estoque dentro da transação (mesma lógica SQL da tarefa 1.3, duplicada propositalmente — ver design.md decisão 3) traduzindo `23514` para `ErrEstoqueInsuficiente`, insere `itens_pedido`; em qualquer erro faz `tx.Rollback()`, no sucesso `tx.Commit()`
- [ ] 3.4 Implementar `Repository.ListarPorUsuario(ctx, usuarioID int) ([]Pedido, error)` (cada `Pedido` já com seus `ItemPedido` carregados)
- [ ] 3.5 Criar `internal/pedidos/service.go` com `Service` (recebe `Repository` e `*events.Publisher`): `Criar` delega ao repository e, em caso de sucesso, publica `pedido.criado` (com `evento`, `usuario_id`, `pedido`) — mesmo padrão de log-e-não-falha em erro de publish já usado em `produtos.Service.Criar`
- [ ] 3.6 Criar `internal/pedidos/handler.go` com `Handler` (recebe `Service` e `*auth.Repository`, pra resolver `claims.Usuario` → `usuario_id`) e os métodos `Criar` (POST `/pedidos`) e `Listar` (GET `/pedidos`)
- [ ] 3.7 Garantir os status codes conforme a spec: 201 (criado), 200 (ok), 400 (lista de itens vazia), 404 (produto inexistente), 409 (estoque insuficiente)

## 4. Wiring e verificação

- [ ] 4.1 Atualizar `cmd/api/main.go`: instanciar `estoque.Repository`/`Handler`, `notificacoes.Repository`/`Consumidor`/`Handler`, `pedidos.Repository`/`Service`/`Handler`
- [ ] 4.2 Iniciar `notificacoes.Consumidor.Iniciar` numa goroutine antes do `http.ListenAndServe`
- [ ] 4.3 Registrar as rotas novas no `http.ServeMux`: `GET /estoque/{produto_id}`, `POST /estoque/{produto_id}/ajustar` (role admin), `GET /notificacoes`, `POST /pedidos`, `GET /pedidos`, todas atrás de `auth.ComAutenticacao`
- [ ] 4.4 `go build ./...` e `go run ./cmd/api` sem erro, com o consumidor de notificações logando que começou a escutar a fila
- [ ] 4.5 Verificação manual via curl: ajustar estoque de um produto como admin, criar um pedido com estoque suficiente (confirma baixa de estoque e 201), criar um pedido sem estoque suficiente (confirma 409 e que nada foi alterado), listar pedidos do usuário, listar notificações do usuário (confirma que a notificação do `pedido.criado` apareceu)
- [ ] 4.6 Verificação manual via curl: tentar ajustar estoque como usuário não-admin (403), criar pedido com produto inexistente (404), criar pedido com lista de itens vazia (400)
