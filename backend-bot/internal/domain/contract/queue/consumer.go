package contract_queue

import "context"

type Consumer interface {
	Subscribe(ctx context.Context, topic string) (<-chan Delivery, error)
	Close(ctx context.Context) error
}
