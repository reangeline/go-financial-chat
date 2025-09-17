package contract_queue

import "context"

type Producer interface {
	Publish(ctx context.Context, key string, payload []byte, headers map[string]string) error
	Close(ctx context.Context) error
}
