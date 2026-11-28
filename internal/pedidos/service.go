package pedidos

import (
	"context"
	"encoding/json"
	"log"

	"catalogo-api/internal/events"
)

// Service orquestra as regras de negócio de pedidos: cria via Repository e
// publica o evento `pedido.criado` no RabbitMQ.
type Service struct {
	repo      *Repository
	publisher *events.Publisher
}

// NovoService cria um Service a partir de suas dependências.
func NovoService(repo *Repository, publisher *events.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

// eventoPedidoCriado é o corpo publicado no exchange `catalogo-eventos`.
// UsuarioID no nível raiz é o que permite o consumidor de notificacoes
// saber que este evento tem um destinatário (ver design.md decisão 1).
type eventoPedidoCriado struct {
	Evento    string `json:"evento"`
	UsuarioID int    `json:"usuario_id"`
	Pedido    Pedido `json:"pedido"`
}

// Criar cria o pedido e publica o evento `pedido.criado`. Falha ao publicar
// não desfaz o pedido: o pedido já foi persistido com sucesso.
func (s *Service) Criar(ctx context.Context, usuarioID int, itens []ItemPedidoEntrada) (Pedido, error) {
	criado, err := s.repo.Criar(ctx, usuarioID, itens)
	if err != nil {
		return Pedido{}, err
	}

	corpo, err := json.Marshal(eventoPedidoCriado{
		Evento:    "pedido.criado",
		UsuarioID: usuarioID,
		Pedido:    criado,
	})
	if err != nil {
		log.Printf("aviso: falha ao serializar evento pedido.criado: %v", err)
		return criado, nil
	}
	if err := s.publisher.Publish(ctx, corpo); err != nil {
		log.Printf("aviso: falha ao publicar evento pedido.criado: %v", err)
	}

	return criado, nil
}

// ListarPorUsuario delega direto ao repository.
func (s *Service) ListarPorUsuario(ctx context.Context, usuarioID int) ([]Pedido, error) {
	return s.repo.ListarPorUsuario(ctx, usuarioID)
}
