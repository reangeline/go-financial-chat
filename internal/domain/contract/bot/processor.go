package contract_bot

import (
	"context"

	contract_job "github.com/reangeline/go-financial-chat/internal/domain/contract/job"
)

// Result indica ao runner como finalizar a Delivery.
type ProcessResult int

const (
	ProcessOK               ProcessResult = iota // processado com sucesso (ack)
	ProcessPermanentFailure                      // erro irrecuperável (nack sem requeue / DLQ)
	ProcessTransientFailure                      // erro transitório (nack com requeue)
)

// StockCommandProcessor orquestra: idempotência → quote → formatação → gravação → publish.
type StockCommandProcessor interface {
	Process(ctx context.Context, job contract_job.StockCommandJob) (ProcessResult, error)
}
