package contract_bot

import (
	"context"
)

type BotResponder interface {
	Respond(ctx context.Context, roomID, correlationID, text, ticker string) error
}
