package contract_queue

import "context"

// Handler processa o payload bruto de uma mensagem da fila.
// Retorno:
//   - ack == true  → dar ACK
//   - requeue == true (com ack==false) → NACK com requeue
//   - err opcional para logging/observabilidade
type Handler interface {
	Handle(ctx context.Context, d Delivery) (ack bool, requeue bool, err error)
}
