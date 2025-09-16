package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
	contract_events "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/events"
	contract_queue "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/queue"
)

type ResultConsumerRabbit struct {
	conn       *amqp.Connection
	ch         *amqp.Channel
	exchange   string
	queue      string
	bindingKey string
	prefetch   int
}

func NewResultConsumerRabbit(
	ctx context.Context,
	uri, exchange, queue, bindingKey string,
	prefetch int,
	autoDeclare bool,
) (*ResultConsumerRabbit, error) {
	if exchange == "" {
		return nil, errors.New("exchange obrigatório")
	}
	if queue == "" {
		queue = "bot.stock.result.q"
	}
	if bindingKey == "" {
		bindingKey = "bot.stock.result"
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

	if autoDeclare {
		if err := ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
			_ = ch.Close()
			_ = conn.Close()
			return nil, fmt.Errorf("declare exchange: %w", err)
		}
		if _, err := ch.QueueDeclare(queue, true, false, false, false, nil); err != nil {
			_ = ch.Close()
			_ = conn.Close()
			return nil, fmt.Errorf("declare queue: %w", err)
		}
		if err := ch.QueueBind(queue, bindingKey, exchange, false, nil); err != nil {
			_ = ch.Close()
			_ = conn.Close()
			return nil, fmt.Errorf("queue bind: %w", err)
		}
	}

	return &ResultConsumerRabbit{
		conn:       conn,
		ch:         ch,
		exchange:   exchange,
		queue:      queue,
		bindingKey: bindingKey,
		prefetch:   prefetch,
	}, nil
}

func (c *ResultConsumerRabbit) Start(ctx context.Context, handler contract_queue.ResultHandler) error {
	fmt.Println(c.queue, "xxxx c.queue")

	msgs, err := c.ch.Consume(c.queue, "bot.stock.result", false, false, false, false, nil)
	fmt.Println(msgs, "xxxx")
	if err != nil {
		return fmt.Errorf("consume: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case d, ok := <-msgs:
			if !ok {
				return errors.New("delivery channel closed")
			}
			var ev contract_events.StockResultEvent
			if err := json.Unmarshal(d.Body, &ev); err != nil {
				log.Printf("result-consumer: invalid json: %v", err)
				_ = d.Nack(false, false)
				continue
			}
			if err := handler.Handle(ctx, ev); err != nil {
				// se for erro transitório, você pode requeue=true
				_ = d.Nack(false, true)
				continue
			}
			_ = d.Ack(false)
		}
	}
}

func (c *ResultConsumerRabbit) Close(ctx context.Context) error {
	var err1, err2 error
	if c.ch != nil {
		err1 = c.ch.Close()
	}
	if c.conn != nil {
		err2 = c.conn.Close()
	}
	if err1 != nil {
		return err1
	}
	return err2
}

var _ contract_queue.ResultConsumer = (*ResultConsumerRabbit)(nil)
