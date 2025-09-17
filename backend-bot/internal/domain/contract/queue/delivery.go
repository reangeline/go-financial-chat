package contract_queue

import "context"

type Delivery interface {
	ID() string
	Key() string
	Headers() map[string]string
	Body() []byte
	Ack(ctx context.Context) error
	Nack(ctx context.Context, requeue bool) error
}
