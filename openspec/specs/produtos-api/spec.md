# Produtos-Api Specification

## Purpose
TBD - created by archiving change `build-catalogo-api`. Update Purpose after reviewing.

## Requirements

### Requirement: Criar produto
O sistema SHALL expor `POST /produtos`, restrito a `role=admin`, recebendo `sku`, `nome` e `preco` em JSON. Ao criar com sucesso, SHALL persistir no Postgres e publicar um evento `produto.criado` no exchange `catalogo-eventos` (RabbitMQ) com os dados do produto criado.

#### Scenario: Admin cria produto com dados válidos
- **WHEN** um admin envia `POST /produtos` com um `sku` ainda não cadastrado
- **THEN** o sistema responde 201 com o produto criado (incluindo `id` gerado) e publica o evento `produto.criado`

#### Scenario: Usuário sem papel admin tenta criar produto
- **WHEN** um usuário com `role=user` envia `POST /produtos`
- **THEN** o sistema responde 403 e não cria nenhum registro

#### Scenario: SKU duplicado
- **WHEN** um admin envia `POST /produtos` com um `sku` que já existe
- **THEN** o sistema responde 409 e não cria nenhum registro nem publica evento

### Requirement: Listar produtos
O sistema SHALL expor `GET /produtos`, acessível a qualquer usuário autenticado, retornando a lista de produtos cadastrados a partir do Postgres.

#### Scenario: Usuário autenticado lista produtos
- **WHEN** um usuário autenticado (qualquer papel) envia `GET /produtos`
- **THEN** o sistema responde 200 com a lista de produtos cadastrados

### Requirement: Buscar produto por id com cache-aside
O sistema SHALL expor `GET /produtos/{id}`, acessível a qualquer usuário autenticado. A busca SHALL seguir o padrão cache-aside: primeiro tenta Redis (chave `produto:<id>`); se ausente, busca no Postgres e popula o cache com TTL de 60 segundos.

#### Scenario: Busca com cache miss
- **WHEN** um usuário autenticado busca um produto cuja chave não está no Redis
- **THEN** o sistema busca no Postgres, grava o resultado no Redis com TTL de 60s, e responde 200 com o produto

#### Scenario: Busca com cache hit
- **WHEN** um usuário autenticado busca um produto cuja chave já está no Redis (dentro do TTL)
- **THEN** o sistema responde 200 com o produto obtido do Redis, sem consultar o Postgres

#### Scenario: Produto inexistente
- **WHEN** um usuário autenticado busca um `id` que não existe no Postgres (e não está em cache)
- **THEN** o sistema responde 404

### Requirement: Atualizar produto
O sistema SHALL expor `PUT /produtos/{id}`, restrito a `role=admin`. Após atualizar com sucesso no Postgres, SHALL invalidar (remover) a chave `produto:<id>` do Redis.

#### Scenario: Admin atualiza produto existente
- **WHEN** um admin envia `PUT /produtos/{id}` com dados válidos para um produto existente
- **THEN** o sistema responde 200 com o produto atualizado, e a chave `produto:<id>` é removida do Redis

#### Scenario: Usuário sem papel admin tenta atualizar
- **WHEN** um usuário com `role=user` envia `PUT /produtos/{id}`
- **THEN** o sistema responde 403 e não altera nenhum registro

### Requirement: Remover produto
O sistema SHALL expor `DELETE /produtos/{id}`, restrito a `role=admin`. Após remover com sucesso do Postgres, SHALL invalidar (remover) a chave `produto:<id>` do Redis.

#### Scenario: Admin remove produto existente
- **WHEN** um admin envia `DELETE /produtos/{id}` para um produto existente
- **THEN** o sistema responde 204, remove o registro do Postgres, e a chave `produto:<id>` é removida do Redis

#### Scenario: Remover produto inexistente
- **WHEN** um admin envia `DELETE /produtos/{id}` para um `id` que não existe
- **THEN** o sistema responde 404
