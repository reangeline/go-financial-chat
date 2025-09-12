package room

import (
	"context"
	"errors"

	"github.com/reangeline/go-financial-chat/internal/app/dto"
)

var (
	ErrChatNotFound = errors.New("chat not found")
	ErrNotMember    = errors.New("user is not a member of this chat")
)

type JoinRoomUseCase interface {
	Execute(ctx context.Context, in dto.JoinInput) (dto.JoinOutput, error)
}
