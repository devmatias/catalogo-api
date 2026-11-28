package pedidos

import "time"

// Pedido representa um pedido feito por um usuário, com seus itens.
type Pedido struct {
	ID        int          `json:"id"`
	UsuarioID int          `json:"usuario_id"`
	Status    string       `json:"status"`
	CriadoEm  time.Time    `json:"criado_em"`
	Itens     []ItemPedido `json:"itens"`
}

// ItemPedido representa uma linha de um pedido já criado.
type ItemPedido struct {
	ID            int     `json:"id"`
	PedidoID      int     `json:"pedido_id"`
	ProdutoID     int     `json:"produto_id"`
	Quantidade    int     `json:"quantidade"`
	PrecoUnitario float64 `json:"preco_unitario"`
}

// ItemPedidoEntrada é o que o cliente envia para pedir um item (sem id, preço
// ou pedido_id — esses são preenchidos pelo sistema na criação).
type ItemPedidoEntrada struct {
	ProdutoID  int `json:"produto_id"`
	Quantidade int `json:"quantidade"`
}
