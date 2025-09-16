// backend-chat/internal/infra/queue/handlers/bot_result_adapter.go
package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	contract_events "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/events"
	contract_queue "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/queue"
)

// Adapter que recebe Delivery (Rabbit) e chama o teu BotResultHandler.
type BotResultAdapter struct {
	inner *BotResultHandler
}

func NewBotResultAdapter(inner *BotResultHandler) *BotResultAdapter {
	return &BotResultAdapter{inner: inner}
}

// Handle implementa contract_queue.Handler
func (a *BotResultAdapter) Handle(ctx context.Context, d contract_queue.Delivery) (ack bool, requeue bool, err error) {
	fmt.Printf("[chat] bot-result recv id=%s key=%s len=%d\n", d.ID(), d.Key(), len(d.Body()))

	var ev contract_events.StockResultEvent
	if uerr := json.Unmarshal(d.Body(), &ev); uerr != nil {
		// payload inválido → descarta (ack=false, requeue=false)
		fmt.Printf("[chat] bot-result unmarshal error id=%s err=%v\n", d.ID(), uerr)
		return false, false, uerr
	}

	fmt.Printf("[chat] bot-result payload room=%s bot=%s corr=%s ticker=%s text=%q\n",
		ev.RoomID, ev.BotUserID, ev.CorrelationID, ev.Ticker, ev.Text)

	// chama teu handler “limpo”
	if err := a.inner.Handle(ctx, ev); err != nil {
		// erro de infra/banco → requeue
		fmt.Printf("[chat] bot-result handler error id=%s err=%v (requeue)\n", d.ID(), err)
		return false, true, err
	}

	fmt.Printf("[chat] bot-result persisted+broadcast OK room=%s\n", ev.RoomID)
	return true, false, nil
}

// garante a interface de fila
var _ contract_queue.Handler = (*BotResultAdapter)(nil)
