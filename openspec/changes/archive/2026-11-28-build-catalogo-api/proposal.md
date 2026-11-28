## Why

O projeto `catalogo-api` existe para consolidar, num único serviço modular e executável, o que foi estudado na Fase 1 do roadmap de Go (REST, Auth JWT/RBAC, Postgres, Redis, mensageria). Hoje existe só o esqueleto de infraestrutura (config, conectores de banco/cache/fila, docker-compose, migration e model) — falta a autenticação e o domínio de produtos (CRUD + cache-aside + evento publicado), que é o que realmente exercita os módulos já conectados e dá uma API consumível de ponta a ponta.

## What Changes

- Adiciona autenticação JWT com dois papéis (`user`, `admin`): usuários persistidos no Postgres (tabela `usuarios`, populada via seed de migration com 2 usuários de teste), login verifica a senha (bcrypt) e emite token, middleware valida o token, middleware de role restringe rotas administrativas.
- Adiciona o domínio `produtos`: repositório (acesso a Postgres), service (regra de negócio, cache-aside via Redis, publicação de evento via RabbitMQ) e handlers HTTP (criar, listar, buscar por id, atualizar, remover).
- Adiciona `cmd/api/main.go`, que liga config + conectores de infraestrutura (já existentes) + auth + produtos num único servidor HTTP escutando numa porta configurável.
- Publica um evento `produto.criado` no exchange `catalogo-eventos` (RabbitMQ) sempre que um produto é criado com sucesso.

## Capabilities

### New Capabilities
- `auth`: emissão de JWT no login, middleware de autenticação (Bearer token) e middleware de autorização por papel (RBAC), reaproveitando os padrões já estudados (go-21, go-22).
- `produtos-api`: CRUD de produtos sobre Postgres, com leitura em cache-aside via Redis (TTL) e publicação de evento de domínio no RabbitMQ ao criar um produto.

### Modified Capabilities
(nenhuma — projeto greenfield, não há specs existentes)

## Impact

- **Código novo**: `migrations/0002_criar_usuarios.*`, `internal/auth/*`, `internal/produtos/repository.go`, `internal/produtos/service.go`, `internal/produtos/handler.go`, `cmd/api/main.go`.
- **Código existente reaproveitado, sem alteração**: `internal/config`, `internal/db`, `internal/cache`, `internal/events`, `internal/produtos/model.go`, `migrations/0001_criar_produtos.*`.
- **Infra**: nenhuma mudança no `docker-compose.yml` — já sobe Postgres, Redis e RabbitMQ.
- **Dependências Go**: `golang.org/x/crypto/bcrypt` (hash de senha) já foi adicionada; `golang-jwt/jwt/v5` (emissão/validação de JWT) será adicionada ao implementar `jwt.go`; `jackc/pgx/v5`, `redis/go-redis/v9` e `rabbitmq/amqp091-go` já estão no `go.mod`.
