package contract_queue

import "context"

type Handler interface {
	Handle(ctx context.Context, d Delivery) (ack bool, requeue bool, err error)
}
