package contract_events

import "context"

type Publisher interface {
	Publish(ctx context.Context, routingKey string, body []byte, headers map[string]string) error
	Close() error
}
