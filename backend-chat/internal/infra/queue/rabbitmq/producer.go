package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	// contract_queue "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/queue"
)

type RabbitProducer struct {
	conn     *amqp.Connection
	ch       *amqp.Channel
	exchange string

	confirms        <-chan amqp.Confirmation
	notifyChanClose <-chan *amqp.Error   // channel close
	notifyConnClose <-chan *amqp.Error   // connection close (opcional)
	notifyBlocked   <-chan amqp.Blocking // <-- vem da CONN

	pubMu   sync.Mutex
	timeout time.Duration
}

// NewRabbitProducer abre conexão, declara o exchange e ativa publisher confirms.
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

	// declara exchange (idempotente)
	if err := ch.ExchangeDeclare(exchange, kind, durable, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("exchange declare: %w", err)
	}

	// habilita confirms UMA vez
	if err := ch.Confirm(false); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("enable confirms: %w", err)
	}

	p := &RabbitProducer{
		conn:            conn,
		ch:              ch,
		exchange:        exchange,
		confirms:        ch.NotifyPublish(make(chan amqp.Confirmation, 256)),
		notifyChanClose: ch.NotifyClose(make(chan *amqp.Error, 1)),       // channel
		notifyConnClose: conn.NotifyClose(make(chan *amqp.Error, 1)),     // (opcional) connection
		notifyBlocked:   conn.NotifyBlocked(make(chan amqp.Blocking, 1)), // <-- AQUI
		timeout:         10 * time.Second,
	}

	// (opcional) goroutine de log de bloqueio/fechamento
	go func() {
		for {
			select {
			case b := <-p.notifyBlocked:
				if b.Active {
					fmt.Println("[RabbitProducer] CONNECTION BLOCKED (flow control)")
				} else {
					fmt.Println("[RabbitProducer] CONNECTION UNBLOCKED")
				}
			case e := <-p.notifyChanClose:
				if e != nil {
					fmt.Printf("[RabbitProducer] CHANNEL closed: %v\n", e)
				}
				return
			case e := <-p.notifyConnClose:
				if e != nil {
					fmt.Printf("[RabbitProducer] CONNECTION closed: %v\n", e)
				}
				return
			case <-ctx.Done():
				return
			}
		}
	}()

	return p, nil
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

	// timeout default se não houver deadline
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, p.timeout)
		defer cancel()
	}

	pub := amqp.Publishing{
		Headers:         h,
		ContentType:     "application/json",
		ContentEncoding: "utf-8",
		DeliveryMode:    amqp.Persistent,
		Body:            payload,
		Timestamp:       time.Now().UTC(),
	}

	// 🔒 serialize publish + wait (a ordem dos confirms é preservada)
	p.pubMu.Lock()
	defer p.pubMu.Unlock()

	// publish com contexto
	if err := p.ch.PublishWithContext(ctx, p.exchange, key, false, false, pub); err != nil {
		return fmt.Errorf("publish: %w", err)
	}

	// aguarda o PRÓXIMO confirm (em ordem)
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
		go func() { err2 = p.conn.Close(); close(done) }()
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

// Implementa a interface
// var _ contract_queue.Producer = (*RabbitProducer)(nil)
