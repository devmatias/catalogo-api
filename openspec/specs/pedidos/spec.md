# Pedidos Specification

## Purpose
TBD - created by archiving change `add-estoque-notificacoes-pedidos`. Update Purpose after reviewing.

## Requirements

### Requirement: Criar pedido
O sistema SHALL expor `POST /pedidos`, acessível a qualquer usuário autenticado, recebendo uma lista de itens (`produto_id`, `quantidade`) em JSON. Para cada item, o sistema SHALL verificar se há quantidade suficiente em estoque antes de confirmar o pedido. Se todos os itens tiverem estoque suficiente, o sistema SHALL, de forma atômica: criar o pedido e seus itens, baixar a quantidade correspondente do estoque de cada produto, e publicar o evento `pedido.criado` (com `usuario_id`, id do pedido e itens) no exchange `catalogo-eventos`. Se qualquer item não tiver estoque suficiente, o sistema SHALL responder com erro e não criar o pedido nem alterar nenhum estoque.

#### Scenario: Pedido com estoque suficiente para todos os itens
- **WHEN** um usuário autenticado envia `POST /pedidos` com uma lista de itens cujas quantidades estão todas disponíveis em estoque
- **THEN** o sistema responde 201 com o pedido criado (incluindo `id` e itens), baixa o estoque de cada produto na quantidade pedida, e publica o evento `pedido.criado`

#### Scenario: Item sem estoque suficiente
- **WHEN** um usuário autenticado envia `POST /pedidos` em que ao menos um item pede quantidade maior que a disponível em estoque
- **THEN** o sistema responde 409, não cria o pedido, não altera nenhum estoque, e não publica evento

#### Scenario: Item referencia produto inexistente
- **WHEN** um usuário autenticado envia `POST /pedidos` com um item cujo `produto_id` não existe na tabela `produtos`
- **THEN** o sistema responde 404, não cria o pedido e não altera nenhum estoque

#### Scenario: Lista de itens vazia
- **WHEN** um usuário autenticado envia `POST /pedidos` sem nenhum item
- **THEN** o sistema responde 400 e não cria nenhum pedido

### Requirement: Listar pedidos do próprio usuário
O sistema SHALL expor `GET /pedidos`, acessível a qualquer usuário autenticado, retornando somente os pedidos cujo `usuario_id` corresponde ao usuário autenticado (via claims do JWT), cada um com seus itens.

#### Scenario: Usuário lista seus próprios pedidos
- **WHEN** um usuário autenticado envia `GET /pedidos`
- **THEN** o sistema responde 200 com a lista de pedidos daquele usuário (com itens), sem incluir pedidos de outros usuários

#### Scenario: Usuário sem pedidos
- **WHEN** um usuário autenticado sem nenhum pedido registrado envia `GET /pedidos`
- **THEN** o sistema responde 200 com uma lista vazia
