package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	contract_queue "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/queue"
)

type RabbitProducer struct {
	conn     *amqp.Connection
	ch       *amqp.Channel
	exchange string

	confirms <-chan amqp.Confirmation // único listener de confirms
	pubMu    sync.Mutex               // serialize publish + wait
	timeout  time.Duration            // timeout padrão p/ confirm
}

// NewRabbitProducer abre conexão, declara o exchange e ativa publisher confirms.
// kind: "direct" | "topic" | "fanout" | "headers"
func NewRabbitProducer(ctx context.Context, uri, exchange, kind string, durable bool) (*RabbitProducer, error) {
	if exchange == "" {
		return nil, errors.New("exchange obrigatório")
	}
	if kind == "" {
		kind = "topic"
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

	// declara o exchange (idempotente)
	if err := ch.ExchangeDeclare(
		exchange,
		kind,
		durable, // durable
		false,   // autoDelete
		false,   // internal
		false,   // noWait
		nil,     // args
	); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("exchange declare: %w", err)
	}

	// habilita publisher confirms UMA vez
	if err := ch.Confirm(false); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("enable confirms: %w", err)
	}

	// registra NotifyPublish UMA vez (buffer razoável)
	confirms := ch.NotifyPublish(make(chan amqp.Confirmation, 256))

	return &RabbitProducer{
		conn:     conn,
		ch:       ch,
		exchange: exchange,
		confirms: confirms,
		timeout:  10 * time.Second, // pode ajustar depois via setter, se quiser
	}, nil
}

func (p *RabbitProducer) Publish(ctx context.Context, key string, payload []byte, headers map[string]string) error {
	if p == nil || p.ch == nil {
		return errors.New("producer not initialized")
	}

	// headers opcionais
	h := amqp.Table{}
	for k, v := range headers {
		h[k] = v
	}

	// garante timeout mesmo se ctx não tiver deadline
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, p.timeout)
		defer cancel()
	}

	pub := amqp.Publishing{
		Headers:         h,
		ContentType:     "application/json",
		ContentEncoding: "utf-8",
		DeliveryMode:    amqp.Persistent, // 2 = persistente
		Body:            payload,
		Timestamp:       time.Now(),
	}

	// 🔒 serialize publish + esperar o próximo confirm (ordem preservada)
	p.pubMu.Lock()
	defer p.pubMu.Unlock()

	// Publish com contexto
	if err := p.ch.PublishWithContext(
		ctx,
		p.exchange, // exchange
		key,        // routing key
		false,      // mandatory
		false,      // immediate (deprecated)
		pub,
	); err != nil {
		return fmt.Errorf("publish: %w", err)
	}

	// aguarda o próximo ACK/NACK do broker
	select {
	case c := <-p.confirms:
		if !c.Ack {
			return errors.New("publish not acknowledged (nack)")
		}
		return nil
	case <-ctx.Done():
		return fmt.Errorf("publish confirm timeout: %w", ctx.Err())
	}
}

func (p *RabbitProducer) Close(ctx context.Context) error {
	var err1, err2 error
	if p.ch != nil {
		err1 = p.ch.Close()
	}
	if p.conn != nil {
		done := make(chan struct{})
		go func() {
			err2 = p.conn.Close()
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

// Garantia de que implementa a interface
var _ contract_queue.Producer = (*RabbitProducer)(nil)
