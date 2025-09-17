package contract_queue

import "context"

// Delivery representa uma mensagem entregue pelo broker.
type Delivery interface {
	// ID único da mensagem (para logs/idempotência).
	ID() string
	// Chave/rota (topic/key) usada no publish.
	Key() string
	// Headers opcionais.
	Headers() map[string]string
	// Corpo bruto da mensagem.
	Body() []byte

	// Confirma processamento bem-sucedido.
	Ack(ctx context.Context) error
	// Nega processamento; requeue controla reentrega.
	Nack(ctx context.Context, requeue bool) error
}
