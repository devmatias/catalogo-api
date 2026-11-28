package notificacoes

import (
	"context"
	"encoding/json"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

const nomeExchange = "catalogo-eventos"
const nomeFila = "notificacoes"

// Consumidor lê todo evento publicado no exchange `catalogo-eventos` e persiste
// como notificação os que carregam um usuario_id destinatário.
type Consumidor struct {
	conn *amqp.Connection
	ch   *amqp.Channel
	repo *Repository
}

// NovoConsumidor conecta no RabbitMQ, declara a fila durável `notificacoes` e a
// vincula ao exchange `catalogo-eventos` já existente.
func NovoConsumidor(url string, repo *Repository) (*Consumidor, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	fila, err := ch.QueueDeclare(nomeFila, true, false, false, false, nil)
	if err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	if err := ch.QueueBind(fila.Name, "", nomeExchange, false, nil); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	return &Consumidor{conn: conn, ch: ch, repo: repo}, nil
}

// envelopeRecebido só declara os campos que o consumidor precisa inspecionar;
// o resto do JSON de cada evento (produto, pedido, ...) é ignorado no Unmarshal.
type envelopeRecebido struct {
	Evento    string `json:"evento"`
	UsuarioID int    `json:"usuario_id"`
}

// Iniciar consome mensagens em loop até o canal de entregas ser fechado.
// Deve ser chamado numa goroutine própria.
func (c *Consumidor) Iniciar(ctx context.Context) error {
	entregas, err := c.ch.ConsumeWithContext(ctx, nomeFila, "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	for entrega := range entregas {
		var env envelopeRecebido
		if err := json.Unmarshal(entrega.Body, &env); err != nil {
			log.Printf("aviso: notificacoes: mensagem ilegível, descartando: %v", err)
			entrega.Ack(false)
			continue
		}

		if env.UsuarioID == 0 {
			entrega.Ack(false)
			continue
		}

		mensagem := "evento recebido: " + env.Evento
		if _, err := c.repo.Criar(ctx, env.UsuarioID, mensagem); err != nil {
			log.Printf("aviso: notificacoes: falha ao persistir, reenfileirando: %v", err)
			entrega.Nack(false, true)
			continue
		}

		entrega.Ack(false)
	}

	return nil
}

// Close libera o canal e a conexão do consumidor.
func (c *Consumidor) Close() error {
	c.ch.Close()
	return c.conn.Close()
}
