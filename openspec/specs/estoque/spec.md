# Estoque Specification

## Purpose
TBD - created by archiving change `add-estoque-notificacoes-pedidos`. Update Purpose after reviewing.

## Requirements

### Requirement: Consultar quantidade em estoque
O sistema SHALL expor `GET /estoque/{produto_id}`, acessível a qualquer usuário autenticado, retornando a quantidade disponível do produto.

#### Scenario: Produto com estoque cadastrado
- **WHEN** um usuário autenticado busca o estoque de um `produto_id` que já teve algum ajuste registrado
- **THEN** o sistema responde 200 com a quantidade atual

#### Scenario: Produto sem estoque cadastrado
- **WHEN** um usuário autenticado busca o estoque de um `produto_id` que nunca teve um ajuste registrado
- **THEN** o sistema responde 404

#### Scenario: Produto inexistente
- **WHEN** um usuário autenticado busca o estoque de um `produto_id` que não existe na tabela `produtos`
- **THEN** o sistema responde 404

### Requirement: Ajustar quantidade em estoque
O sistema SHALL expor `POST /estoque/{produto_id}/ajustar`, restrito a `role=admin`, recebendo um `delta` (inteiro, positivo para entrada ou negativo para saída) em JSON. Se não existir registro de estoque para o produto, o primeiro ajuste cria o registro. A quantidade resultante SHALL nunca ser negativa.

#### Scenario: Admin registra entrada em produto sem estoque cadastrado
- **WHEN** um admin envia `POST /estoque/{produto_id}/ajustar` com `delta` positivo para um produto que nunca teve estoque registrado
- **THEN** o sistema cria o registro de estoque com a quantidade igual ao `delta` e responde 200 com a quantidade atual

#### Scenario: Admin registra entrada em produto com estoque existente
- **WHEN** um admin envia um `delta` positivo para um produto que já tem estoque registrado
- **THEN** o sistema soma o `delta` à quantidade existente e responde 200 com a nova quantidade

#### Scenario: Admin registra saída válida
- **WHEN** um admin envia um `delta` negativo cujo valor absoluto é menor ou igual à quantidade disponível
- **THEN** o sistema subtrai o `delta` da quantidade e responde 200 com a nova quantidade

#### Scenario: Saída maior que o disponível
- **WHEN** um admin envia um `delta` negativo cujo valor absoluto é maior que a quantidade disponível (incluindo o caso de não haver estoque cadastrado)
- **THEN** o sistema responde 409 e não altera nenhum registro

#### Scenario: Usuário sem papel admin tenta ajustar
- **WHEN** um usuário com `role=user` envia `POST /estoque/{produto_id}/ajustar`
- **THEN** o sistema responde 403 e não altera nenhum registro

#### Scenario: Ajuste em produto inexistente
- **WHEN** um admin envia `POST /estoque/{produto_id}/ajustar` para um `produto_id` que não existe na tabela `produtos`
- **THEN** o sistema responde 404 e não cria nenhum registro
