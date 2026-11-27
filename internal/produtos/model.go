package produtos

import "time"

type Produto struct {
	ID       int       `json:"id"`
	SKU      string    `json:"sku"`
	Nome     string    `json:"nome"`
	Preco    float64   `json:"preco"`
	CriadoEm time.Time `json:"criado_em"`
}
