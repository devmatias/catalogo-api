## 1. Auth

- [x] 1.1 Criar migration `migrations/0002_criar_usuarios.{up,down}.sql`: tabela `usuarios` (id, nome único, senha_hash, role) com seed dos 2 usuários de teste (admin/admin123 role admin, joao/user123 role user, hash bcrypt pré-calculado)
- [x] 1.2 Criar `internal/auth/usuarios.go` como repository que busca usuário por nome no Postgres (`BuscarUsuario(ctx context.Context, nome string) (Usuario, error)`)
- [x] 1.3 Criar `internal/auth/jwt.go` com `GerarToken(usuario, role string) (string, error)` e `ValidarToken(tokenString string) (*Claims, error)`
- [x] 1.4 Criar `internal/auth/middleware.go` com `ComAutenticacao(proximo http.Handler) http.Handler` (valida Bearer token) e `ComRole(role string, proximo http.Handler) http.Handler` (valida RBAC)
- [x] 1.5 Criar `internal/auth/handler.go` com `HandlerLogin` para `POST /login` (busca usuário via repository, verifica senha com bcrypt, emite token)

## 2. Produtos - repository

- [x] 2.1 Criar `internal/produtos/repository.go` com `Repository` (recebe `*sql.DB`) e métodos `Criar`, `ListarTodos`, `BuscarPorID`, `Atualizar`, `Remover`, cada um usando `context.Context` e placeholders parametrizados

## 3. Produtos - service

- [x] 3.1 Criar `internal/produtos/service.go` com `Service` (recebe `Repository`, `*redis.Client`, `*events.Publisher`)
- [x] 3.2 Implementar `Criar`: grava via repository; em caso de sucesso, publica `produto.criado` (JSON do produto) no RabbitMQ
- [x] 3.3 Implementar `BuscarPorID` com cache-aside: tenta `GET produto:<id>` no Redis; em cache miss, busca no Postgres e grava no Redis com TTL de 60s
- [x] 3.4 Implementar `Atualizar`: atualiza via repository e, em caso de sucesso, remove `produto:<id>` do Redis
- [x] 3.5 Implementar `Remover`: remove via repository e, em caso de sucesso, remove `produto:<id>` do Redis
- [x] 3.6 Implementar `ListarTodos`: delega direto ao repository, sem cache

## 4. Produtos - handler

- [x] 4.1 Criar `internal/produtos/handler.go` com `Handler` (recebe `Service`) e os métodos HTTP: `Criar` (POST), `Listar` (GET), `BuscarPorID` (GET /{id}), `Atualizar` (PUT /{id}), `Remover` (DELETE /{id})
- [x] 4.2 Garantir os status codes conforme a spec: 201 (criado), 200 (ok), 204 (removido), 403 (sem permissão), 404 (não encontrado), 409 (sku duplicado)

## 5. Wiring (main.go)

- [ ] 5.1 Criar `cmd/api/main.go`: carregar `config.Load()`, conectar `db.Connect`, `cache.Connect`, `events.Connect`
- [ ] 5.2 Montar o `http.ServeMux` com as rotas de `/login` e `/produtos*`, aplicando `ComAutenticacao`/`ComRole` conforme a spec de `auth`
- [ ] 5.3 Aplicar as migrations (via `golang-migrate`, reaproveitando o padrão do go-32) antes de começar a servir requisições
- [ ] 5.4 Iniciar `http.ListenAndServe` na porta de `config.Port`, com log de inicialização

## 6. Verificação manual (end-to-end)

- [ ] 6.1 `docker compose up -d` (Postgres, Redis, RabbitMQ já definidos)
- [ ] 6.2 `go run ./cmd/api` e confirmar que inicia sem erro
- [ ] 6.3 Via curl: login como admin → criar produto → listar → buscar por id duas vezes (confirmar cache hit na segunda) → atualizar → remover
- [ ] 6.4 Confirmar no painel do RabbitMQ (`http://localhost:15672`) que o evento `produto.criado` foi publicado ao criar um produto
- [ ] 6.5 Confirmar que um usuário com role `user` recebe 403 ao tentar criar/atualizar/remover produto
