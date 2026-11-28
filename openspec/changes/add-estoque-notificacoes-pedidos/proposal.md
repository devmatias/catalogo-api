## Why

A change `build-catalogo-api` entregou a base da Fase 1 (auth JWT/RBAC, produtos com cache-aside e publicação de evento no RabbitMQ), mas o projeto só *produz* eventos — nenhum consumidor jamais os lê, e o catálogo de produtos existe isolado de qualquer fluxo de negócio real (não há como reservar, comprar ou ser avisado sobre nada). Esta change fecha esse ciclo: adiciona controle de estoque, um consumidor de mensagens (fechando o padrão produtor/consumidor do RabbitMQ) e um fluxo de pedido que amarra usuários, produtos, estoque e notificações.

## What Changes

- Nova tabela e domínio `estoque`: quantidade disponível por produto, com endpoint de consulta e endpoint de ajuste manual (entrada/saída), restrito a `role=admin`, sem cache (dado mutável com frequência).
- Novo domínio `notificacoes`, introduzindo o primeiro **consumidor** RabbitMQ do projeto: uma fila própria vinculada ao exchange fanout `catalogo-eventos` já existente. O consumidor recebe todo evento publicado no exchange, mas só persiste como notificação os que trazem um `usuario_id` destinatário (hoje, apenas `pedido.criado`); eventos sem destinatário (como `produto.criado`) são reconhecidos e descartados sem persistir. Endpoint para o usuário autenticado listar suas próprias notificações.
- Novo domínio `pedidos`: cria um pedido para o usuário autenticado a partir de uma lista de itens (produto + quantidade), validando estoque disponível, baixando o estoque atomicamente e publicando o evento `pedido.criado` — que o consumidor de `notificacoes` processa. Endpoint para o usuário listar seus próprios pedidos.
- **Fora de escopo**: cancelamento de pedido, pagamento, mudança de status de pedido além da criação, edição de estoque em lote, e qualquer UI de notificações além de listagem simples.

## Capabilities

### New Capabilities
- `estoque`: consulta e ajuste administrativo da quantidade disponível de cada produto.
- `notificacoes`: consumo assíncrono de eventos do RabbitMQ e listagem de notificações por usuário.
- `pedidos`: criação de pedidos com validação/baixa de estoque e publicação do evento `pedido.criado`.

### Modified Capabilities
(nenhuma — `auth` e `produtos-api` não têm requisitos alterados; `pedidos` só consome o que já existe)

## Impact

- **Código novo**:
  - `migrations/0003_criar_estoque.{up,down}.sql`, `migrations/0004_criar_notificacoes.{up,down}.sql`, `migrations/0005_criar_pedidos.{up,down}.sql`
  - `internal/estoque/{model,repository,service,handler}.go`
  - `internal/notificacoes/{model,repository,consumer,handler}.go`
  - `internal/pedidos/{model,repository,service,handler}.go`
  - Atualização de `cmd/api/main.go`: novas rotas (`/estoque/*`, `/notificacoes`, `/pedidos*`) e start do consumidor de `notificacoes` como goroutine de background antes do `http.ListenAndServe`.
- **Dependências Go**: nenhuma nova — `github.com/rabbitmq/amqp091-go` (já usado para publish) também cobre consumo (`Channel.Consume`).
- **Sistemas afetados**: Postgres (3 tabelas novas), RabbitMQ (primeira fila/consumidor do projeto).
