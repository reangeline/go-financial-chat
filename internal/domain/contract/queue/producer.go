package contract_queue

import "context"

// Producer publica mensagens em um tópico/fila.
type Producer interface {
	// Publish envia o payload bruto para a rota/key informada.
	// headers são metadados opcionais (ex.: content-type, correlation-id).
	Publish(ctx context.Context, key string, payload []byte, headers map[string]string) error

	// Close libera recursos do producer.
	Close(ctx context.Context) error
}
