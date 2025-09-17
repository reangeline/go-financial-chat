package contract_bot

import (
	"context"

	contract_job "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/job"
)

type BotDispatcher interface {
	EnqueueStockCommand(ctx context.Context, job contract_job.StockCommandJob) error
}
