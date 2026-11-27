## Context

`catalogo-api` é um projeto de estudo (Go, Fase 1 do roadmap de backend) que já tem a infraestrutura plugada (Postgres, Redis, RabbitMQ via docker-compose; conectores em `internal/db`, `internal/cache`, `internal/events`; migration e model de `Produto`). Falta a camada de autenticação e o domínio de negócio (`produtos`) que efetivamente usa essa infraestrutura, mais o `main.go` que liga tudo. O código é escrito e explicado incrementalmente junto com o usuário, que está aprendendo Go — por isso as decisões abaixo favorecem padrões já estudados nas lições anteriores (go-21 a go-39) em vez de introduzir bibliotecas/abstrações novas sem necessidade.

## Goals / Non-Goals

**Goals:**
- Expor uma API HTTP real, consumível (curl/Postman/navegador), cobrindo CRUD de produtos.
- Proteger rotas de escrita com autenticação (JWT) e autorização por papel (RBAC: `user` só lê, `admin` cria/edita/remove).
- Demonstrar cache-aside de leitura (Redis) e publicação de evento de domínio (RabbitMQ) de forma end-to-end, reaproveitando os padrões dos go-2x/3x.
- Manter a separação modular já criada (`internal/<infra>` vs `internal/produtos`), com `produtos` dividido em `model` / `repository` / `service` / `handler`.

**Non-Goals:**
- Sistema de cadastro/gestão de usuários (sem fluxo de registro, sem endpoint de criação de usuário, sem gestão de roles por um admin). A tabela `usuarios` existe só para dar persistência real aos 2 usuários de teste — eles são inseridos via seed na migration, não por cadastro dinâmico.
- Outbox pattern (publicar evento na mesma transação do banco, com um processo separado relendo a tabela de outbox). Fica como melhoria futura explícita — aqui o evento é publicado logo após o commit do INSERT, o que é simples mas tem uma janela pequena de inconsistência (ver Riscos).
- Containerizar a própria API (Dockerfile para o binário Go). Isso é conteúdo da Fase 2 (Docker a fundo) — por enquanto a API roda localmente via `go run`, só as dependências (Postgres/Redis/RabbitMQ) vêm do docker-compose.
- Refresh token, logout/revogação de JWT, rate limiting na API (já estudados isoladamente em lições anteriores, mas fora do escopo desta change).

## Decisions

### Roteamento: `net/http` + `ServeMux` (Go 1.22+), não Gin
Decisão: usar o `http.ServeMux` nativo com padrões de método+path (`"POST /produtos"`), igual aos exemplos de auth/RBAC (go-21, go-22), em vez do Gin (usado só no go-16, isoladamente).
Alternativas consideradas: Gin reduziria boilerplate de binding/JSON, mas adicionaria uma dependência grande e um estilo (`gin.Context`) diferente do que foi usado nas lições de auth que este projeto reaproveita diretamente. Como o objetivo é consolidar o que já foi ensinado, `net/http` puro mantém consistência.

### Login: usuários persistidos no Postgres (tabela `usuarios`), senha com hash bcrypt
Decisão: uma migration (`0002_criar_usuarios`) cria a tabela `usuarios` (id, nome único, senha_hash, role) e insere, via seed na própria migration, os 2 usuários de teste (`admin`/role `admin`, `joao`/role `user`) com senha já em hash bcrypt. `internal/auth` expõe um repository (`BuscarUsuario(ctx, nome) (Usuario, error)`) que busca por nome no Postgres. O endpoint `POST /login` busca o usuário, compara a senha com `bcrypt.CompareHashAndPassword`, e só então emite o JWT (reaproveitando `golang-jwt/jwt/v5`, como em go-21/go-22).
Alternativas consideradas: a primeira versão desta decisão usava um `map[string]Usuario` fixo em memória — simples, e suficiente para isolar o conceito de JWT/RBAC. Foi revisada porque o domínio `pedidos` (fora do escopo desta change, mas já planejado) vai precisar referenciar o usuário autor do pedido por chave estrangeira; um usuário que só existe num mapa em memória, sem id persistente, não serve pra isso. Mover para o Postgres agora evita reescrever essa camada de novo quando `pedidos` chegar, e reaproveita o padrão de repository já usado em `produtos`. O cadastro dinâmico de usuário continua fora de escopo (ver Non-Goals) — a tabela só existe com os 2 usuários fixos inseridos via migration.

### Camadas do domínio `produtos`: repository → service → handler
Decisão: `repository.go` só executa SQL (sem regra de negócio); `service.go` orquestra repository + cache + eventos (cache-aside, invalidação, publicação); `handler.go` só traduz HTTP ↔ chamadas de service (parse de JSON/path params, status codes).
Alternativas consideradas: colocar tudo num único arquivo "handler" (como nas lições soltas) seria mais rápido, mas não demonstraria separação de responsabilidades — um dos objetivos explícitos de modularizar o aprendizado.

### Cache-aside: chave `produto:<id>`, TTL de 60s, invalidação ativa em update/delete
Decisão: `GET /produtos/{id}` segue o padrão do go-30 (tenta Redis, senão busca Postgres e popula o cache). Em `PUT`/`DELETE`, o service chama `DEL produto:<id>` no Redis logo após o commit no Postgres, para não esperar o TTL expirar servindo dado desatualizado.
Alternativas consideradas: TTL curto sem invalidação ativa (mais simples, mas o usuário veria dado velho por até 60s após editar); invalidação ativa resolve isso com uma linha extra de código, valendo o custo.

### Evento de domínio: publicação direta pós-commit, não outbox
Decisão: `service.Criar` primeiro grava no Postgres (via repository), e só em caso de sucesso publica `produto.criado` no RabbitMQ (via `events.Publisher`, reaproveitando go-34/35).
Alternativas consideradas: outbox pattern (gravar o evento na mesma transação do INSERT, e um processo separado relendo e publicando) é mais robusto — sobrevive a uma falha do RabbitMQ sem perder o evento — mas foi explicitamente deixado de fora do escopo da Fase 1 pelo usuário. Risco documentado abaixo.

## Risks / Trade-offs

- [Risco] Publicação direta pós-commit: se o RabbitMQ estiver indisponível no instante do `Publish`, o produto já foi criado no Postgres mas o evento se perde — nenhum consumidor saberá que aquele produto existe. → Mitigação: aceito como trade-off conhecido nesta fase; documentado como gatilho natural para uma change futura implementando outbox pattern.
- [Risco] Usuários fixos via seed de migration: não existe cadastro de usuário real — adicionar um novo usuário de teste exige uma nova migration, não um endpoint. → Mitigação: aceito como trade-off nesta fase (fora de escopo por decisão explícita, ver Non-Goals); se o projeto crescer, vira uma nova capability (`user-management`) com endpoint de registro de verdade.
- [Risco] Cache (Redis) e banco (Postgres) podem ficar inconsistentes por até o tempo entre o commit e o `DEL` do cache (uma janela pequena, não-transacional). → Mitigação: aceitável para o escopo de estudo; TTL de 60s limita o "pior caso" caso o `DEL` falhe silenciosamente.

## Migration Plan

Não aplicável — projeto greenfield, sem usuários em produção. A ordem de implementação (tasks.md) já é a própria "migração": infraestrutura (feita) → auth → produtos (repository → service → handler) → `main.go` → smoke test manual via curl.

## Open Questions

- Nenhuma pendente — se surgir dúvida de escopo durante a implementação (ex: paginação em `GET /produtos`), decidir no momento e registrar aqui antes de seguir.
