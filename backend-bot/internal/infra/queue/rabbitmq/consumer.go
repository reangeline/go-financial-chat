package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	contract_queue "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/queue"
)

type RabbitConsumer struct {
	conn     *amqp.Connection
	ch       *amqp.Channel
	exchange string
	queue    string
	prefetch int
	durable  bool
}

func NewRabbitConsumer(ctx context.Context, uri, exchange, queue string, prefetch int, durable bool) (*RabbitConsumer, error) {
	if exchange == "" || queue == "" {
		return nil, errors.New("exchange e queue são obrigatórios")
	}
	if prefetch <= 0 {
		prefetch = 10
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

	if err := ch.Qos(prefetch, 0, false); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("qos: %w", err)
	}

	_, err = ch.QueueDeclare(
		queue,
		durable,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("queue declare: %w", err)
	}

	return &RabbitConsumer{
		conn:     conn,
		ch:       ch,
		exchange: exchange,
		queue:    queue,
		prefetch: prefetch,
		durable:  durable,
	}, nil
}

func (c *RabbitConsumer) Subscribe(ctx context.Context, key string, handler contract_queue.Handler) error {
	if c == nil || c.ch == nil {
		return errors.New("consumer not initialized")
	}

	if err := c.ch.QueueBind(c.queue, key, c.exchange, false, nil); err != nil {
		return fmt.Errorf("queue bind: %w", err)
	}

	deliveries, err := c.ch.Consume(
		c.queue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("consume: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case d, ok := <-deliveries:
			if !ok {
				return errors.New("deliveries channel closed")
			}

			w := &rabbitDelivery{d: d}
			ack, requeue, hErr := handler.Handle(ctx, w)

			if w.ackedOrNacked {
				continue
			}

			if hErr != nil {
				if err := w.Nack(ctx, requeue || true); err != nil {
					_ = w.Nack(ctx, false)
				}
				continue
			}

			if ack {
				_ = w.Ack(ctx)
				continue
			}

			_ = w.Ack(ctx)
		}
	}
}

func (c *RabbitConsumer) Close(ctx context.Context) error {
	var err1, err2 error
	if c.ch != nil {
		err1 = c.ch.Close()
	}
	if c.conn != nil {
		done := make(chan struct{})
		go func() {
			err2 = c.conn.Close()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		case <-ctx.Done():
		}
	}
	if err1 != nil {
		return err1
	}
	return err2
}

type rabbitDelivery struct {
	d             amqp.Delivery
	ackedOrNacked bool
}

func (r *rabbitDelivery) ID() string {
	if r.d.MessageId != "" {
		return r.d.MessageId
	}
	return strconv.FormatUint(uint64(r.d.DeliveryTag), 10)
}
func (r *rabbitDelivery) Key() string { return r.d.RoutingKey }
func (r *rabbitDelivery) Headers() map[string]string {
	out := make(map[string]string, len(r.d.Headers))
	for k, v := range r.d.Headers {
		if s, ok := v.(string); ok {
			out[k] = s
		}
	}
	return out
}
func (r *rabbitDelivery) Body() []byte { return r.d.Body }

func (r *rabbitDelivery) Ack(ctx context.Context) error {
	r.ackedOrNacked = true
	return r.d.Ack(false)
}
func (r *rabbitDelivery) Nack(ctx context.Context, requeue bool) error {
	r.ackedOrNacked = true
	return r.d.Nack(false, requeue)
}

var _ contract_queue.Delivery = (*rabbitDelivery)(nil)
