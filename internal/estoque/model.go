package estoque

// Estoque representa a quantidade disponível de um produto.
type Estoque struct {
	ProdutoID  int `json:"produto_id"`
	Quantidade int `json:"quantidade"`
}
