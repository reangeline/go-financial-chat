package contract_bot

import (
	"context"

	contract_job "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/job"
)

// BotDispatcher publica jobs do bot em uma fila/roteador.
type BotDispatcher interface {
	// EnqueueStockCommand publica um job StockCommandJob na rota apropriada.
	EnqueueStockCommand(ctx context.Context, job contract_job.StockCommandJob) error
}
