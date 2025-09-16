package contract_queue

import (
	"context"

	contract_job "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/job"
)

// Producer publica comandos para o bot.
type Producer interface {
	PublishStockCommand(ctx context.Context, job contract_job.StockCommandJob) error

	Close(ctx context.Context) error
}
