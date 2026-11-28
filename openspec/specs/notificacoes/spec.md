# Notificacoes Specification

## Purpose
TBD - created by archiving change `add-estoque-notificacoes-pedidos`. Update Purpose after reviewing.

## Requirements

### Requirement: Consumir eventos do RabbitMQ
O sistema SHALL manter uma fila própria vinculada (bind) ao exchange fanout `catalogo-eventos` já existente, consumindo toda mensagem publicada nele. Para cada mensagem recebida cujo corpo JSON inclua um `usuario_id` destinatário, o sistema SHALL persistir uma notificação (usuario_id, mensagem, lida=false, criado_em). Mensagens sem `usuario_id` identificável SHALL ser reconhecidas (ack) e descartadas sem persistir notificação.

#### Scenario: Evento com destinatário identificável
- **WHEN** uma mensagem `pedido.criado` (que inclui `usuario_id`) é publicada no exchange `catalogo-eventos`
- **THEN** o sistema persiste uma notificação para aquele `usuario_id`, com `lida=false`

#### Scenario: Evento sem destinatário identificável
- **WHEN** uma mensagem `produto.criado` (que não inclui `usuario_id`) é publicada no exchange `catalogo-eventos`
- **THEN** o sistema reconhece a mensagem (ack) e não persiste nenhuma notificação

#### Scenario: Reinício do serviço não perde eventos pendentes
- **WHEN** o serviço é reiniciado enquanto há mensagens não processadas na fila
- **THEN** ao subir de novo, o consumidor retoma o processamento das mensagens pendentes na fila (a fila é durável, como o exchange)

### Requirement: Listar notificações do usuário autenticado
O sistema SHALL expor `GET /notificacoes`, acessível a qualquer usuário autenticado, retornando somente as notificações cujo `usuario_id` corresponde ao usuário autenticado (via claims do JWT), ordenadas das mais recentes para as mais antigas.

#### Scenario: Usuário autenticado lista suas notificações
- **WHEN** um usuário autenticado envia `GET /notificacoes`
- **THEN** o sistema responde 200 com a lista de notificações daquele usuário, sem incluir notificações de outros usuários

#### Scenario: Usuário sem notificações
- **WHEN** um usuário autenticado sem nenhuma notificação registrada envia `GET /notificacoes`
- **THEN** o sistema responde 200 com uma lista vazia
