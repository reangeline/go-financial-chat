package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	contract_events "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/events"
)

type RabbitPublisher struct {
	conn     *amqp.Connection
	ch       *amqp.Channel
	exchange string
}

func NewRabbitPublisher(uri, exchange string) (*RabbitPublisher, error) {
	if uri == "" {
		return nil, errors.New("rabbit URI obrigatório")
	}
	if exchange == "" {
		return nil, errors.New("exchange obrigatório")
	}

	conn, err := amqp.DialConfig(uri, amqp.Config{
		Properties: amqp.Table{"product": "financial-chat"},
	})
	if err != nil {
		return nil, fmt.Errorf("rabbitmq dial: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("rabbitmq channel: %w", err)
	}

	if err := ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("exchange declare: %w", err)
	}

	return &RabbitPublisher{conn: conn, ch: ch, exchange: exchange}, nil
}

func (p *RabbitPublisher) Publish(ctx context.Context, key string, payload []byte, headers map[string]string) error {
	if p == nil || p.ch == nil {
		return errors.New("publisher not initialized")
	}

	h := amqp.Table{}
	for k, v := range headers {
		h[k] = v
	}

	pub := amqp.Publishing{
		Headers:      h,
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         payload,
		Timestamp:    time.Now().UTC(),
	}
	return p.ch.PublishWithContext(ctx, p.exchange, key, false, false, pub)
}

func (p *RabbitPublisher) Close() error {
	if p.ch != nil {
		_ = p.ch.Close()
	}
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

var _ contract_events.Publisher = (*RabbitPublisher)(nil)
