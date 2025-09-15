package contract_bot

import "context"

// Runner consome a fila e chama o processor.
type Runner interface {
	// Start inicia o loop de consumo (bloqueante até ctx encerrar).
	Start(ctx context.Context) error
	// Stop solicita parada graciosa (opcional conforme implementação).
	Stop(ctx context.Context) error
}
