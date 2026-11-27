package events

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

const nomeExchange = "catalogo-eventos"

// Publisher encapsula a conexao+channel do RabbitMQ (go-34/go-35) atras de
// uma interface pequena -- o resto da aplicacao so conhece "Publish",
// nunca o AMQP por baixo.
type Publisher struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func Connect(url string) (*Publisher, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	if err := ch.ExchangeDeclare(nomeExchange, "fanout", true, false, false, false, nil); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	return &Publisher{conn: conn, ch: ch}, nil
}

func (p *Publisher) Publish(ctx context.Context, corpo []byte) error {
	return p.ch.PublishWithContext(ctx, nomeExchange, "", false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         corpo,
		DeliveryMode: amqp.Persistent,
	})
}

func (p *Publisher) Close() error {
	p.ch.Close()
	return p.conn.Close()
}
