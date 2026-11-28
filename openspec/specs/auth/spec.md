# Auth Specification

## Purpose
TBD - created by archiving change `build-catalogo-api`. Update Purpose after reviewing.

## Requirements

### Requirement: Emissão de token no login
O sistema SHALL expor `POST /login` recebendo usuário e senha em JSON e, se as credenciais corresponderem a um usuário cadastrado na tabela `usuarios` do Postgres (senha verificada via bcrypt), SHALL retornar um JWT assinado (HS256) contendo o papel (`role`) do usuário e expiração de 1 hora.

#### Scenario: Login com credenciais válidas
- **WHEN** o cliente envia `POST /login` com usuário e senha corretos
- **THEN** o sistema responde 200 com um corpo JSON contendo o campo `token`

#### Scenario: Login com credenciais inválidas
- **WHEN** o cliente envia `POST /login` com usuário inexistente ou senha incorreta
- **THEN** o sistema responde 401 sem revelar se o problema foi o usuário ou a senha

### Requirement: Autenticação via Bearer token
Toda rota protegida SHALL exigir o cabeçalho `Authorization: Bearer <token>`. O sistema SHALL validar a assinatura e a expiração do token antes de encaminhar a requisição ao handler, disponibilizando os claims (incluindo `role`) no contexto da requisição.

#### Scenario: Requisição sem token
- **WHEN** uma rota protegida recebe uma requisição sem o cabeçalho `Authorization`
- **THEN** o sistema responde 401 e não executa o handler da rota

#### Scenario: Requisição com token inválido ou expirado
- **WHEN** uma rota protegida recebe um token malformado, com assinatura inválida, ou expirado
- **THEN** o sistema responde 401 e não executa o handler da rota

#### Scenario: Requisição com token válido
- **WHEN** uma rota protegida recebe um token válido e não expirado
- **THEN** o sistema executa o handler da rota, com os claims do token disponíveis via contexto

### Requirement: Autorização por papel (RBAC)
Rotas administrativas SHALL exigir que o claim `role` do token seja `admin`. Rotas de leitura SHALL aceitar qualquer papel autenticado (`user` ou `admin`).

#### Scenario: Usuário sem o papel exigido
- **WHEN** um token com `role=user` acessa uma rota que exige `role=admin`
- **THEN** o sistema responde 403

#### Scenario: Usuário com o papel exigido
- **WHEN** um token com `role=admin` acessa uma rota que exige `role=admin`
- **THEN** o sistema executa o handler da rota normalmente
