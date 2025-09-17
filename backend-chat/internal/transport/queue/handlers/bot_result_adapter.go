// backend-chat/internal/infra/queue/handlers/bot_result_adapter.go
package handlers

import (
	"context"
	"encoding/json"

	contract_events "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/events"
	contract_queue "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/queue"
)

type BotResultAdapter struct {
	inner *BotResultHandler
}

func NewBotResultAdapter(inner *BotResultHandler) *BotResultAdapter {
	return &BotResultAdapter{inner: inner}
}

func (a *BotResultAdapter) Handle(ctx context.Context, d contract_queue.Delivery) (ack bool, requeue bool, err error) {
	var ev contract_events.StockResultEvent
	if uerr := json.Unmarshal(d.Body(), &ev); uerr != nil {
		return false, false, uerr
	}

	if err := a.inner.Handle(ctx, ev); err != nil {
		return false, true, err
	}

	return true, false, nil
}

var _ contract_queue.Handler = (*BotResultAdapter)(nil)
