package contract_queue

import "context"

// Handler é a função de processamento de uma Delivery.
type Handler interface {
	Handle(ctx context.Context, d Delivery) (ack bool, requeue bool, err error)
}

// Consumer assina uma rota/key e processa mensagens via Handler.
type Consumer interface {
	// Subscribe inicia o consumo da key/rota e chama o handler para cada mensagem.
	// Implementações devem gerenciar concorrência interna e backoff.
	Subscribe(ctx context.Context, key string, handler Handler) error

	// Close libera recursos do consumer.
	Close(ctx context.Context) error
}
