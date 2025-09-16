package bot

import (
	"context"
	"encoding/json"
	"time"

	contract_events "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/events"
)

type RabbitResponder struct {
	pub contract_events.Publisher
}

func NewRabbitResponder(pub contract_events.Publisher) *RabbitResponder {
	return &RabbitResponder{pub: pub}
}

type stockResultEvent struct {
	RoomID        string `json:"room_id"`
	BotUserID     string `json:"author_id"`
	Text          string `json:"text"`
	CorrelationID string `json:"correlation_id"`
	Ticker        string `json:"ticker"`
	GeneratedAt   string `json:"generated_at"`
}

func (r *RabbitResponder) Respond(ctx context.Context, roomID, botUserID, correlationID, text, ticker string) error {
	ev := stockResultEvent{
		RoomID:        roomID,
		BotUserID:     botUserID,
		Text:          text,
		CorrelationID: correlationID,
		Ticker:        ticker,
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	body, _ := json.Marshal(ev)

	headers := map[string]string{
		"room_id":        roomID,
		"correlation_id": correlationID,
		"ticker":         ticker,
	}

	// publica SEM depender de config para a routing key → usa a const do pacote bot
	return r.pub.Publish(ctx, BotResultRoutingKey, body, headers)
}
