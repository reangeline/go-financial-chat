package contract_queue

import "context"

// Delivery modela uma entrega do broker (ex.: RabbitMQ).

// Consumer assina um tópico/rota e entrega mensagens via channel.
type Consumer interface {
	Subscribe(ctx context.Context, topic string) (<-chan Delivery, error)
	Close(ctx context.Context) error
}
