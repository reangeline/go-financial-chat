package contract

import (
	entity_message "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/message"
)

var ErrMessageNotFound = errMessageNotFound("message not found")

type errMessageNotFound string

func (e errMessageNotFound) Error() string { return string(e) }

type ListLastMessagesUseCase interface {
	Execute(authorID, roomID string, limit int) ([]entity_message.Message, error)
}
