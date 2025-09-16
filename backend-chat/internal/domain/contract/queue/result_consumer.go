package contract_queue

import (
	"context"

	contract_events "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/events"
)

// ResultHandler é chamada para cada evento bot.stock.result consumido.
type ResultHandler interface {
	Handle(ctx context.Context, ev contract_events.StockResultEvent) error
}

// ResultConsumer controla o lifecycle do consumo do evento do bot.
type ResultConsumer interface {
	Start(ctx context.Context, handler ResultHandler) error
	Close(ctx context.Context) error
}
