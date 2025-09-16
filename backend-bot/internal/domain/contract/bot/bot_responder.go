package contract_bot

import (
	"context"
)

// BotResponder representa algo capaz de responder uma mensagem processada pelo bot.
// Pode ser implementado via RabbitMQ (publicar evento), HTTP callback, etc.
type BotResponder interface {
	Respond(ctx context.Context, roomID, correlationID, text, ticker string) error
}
