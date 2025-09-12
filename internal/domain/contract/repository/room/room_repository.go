package chat

import (
	"context"

	entity "github.com/reangeline/go-financial-chat/internal/domain/entity/room"
)

type RoomRepository interface {
	Get(ctx context.Context, chatID string) (entity.Room, error)
	IsMember(ctx context.Context, chatID, userID string) (bool, error)
}
