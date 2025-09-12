package message

import (
	"context"

	entity "github.com/reangeline/go-financial-chat/internal/domain/entity/message"
)

type MessageRepository interface {
	ListRecent(ctx context.Context, chatID string, limit int) ([]entity.Message, error)
	ListBeforeID(ctx context.Context, chatID, beforeMessageID string, limit int) ([]entity.Message, error)
}
