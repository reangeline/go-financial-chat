package contract

import (
	entity_message "github.com/reangeline/go-financial-chat/internal/domain/entity/message"
)

type SendMessageUseCase interface {
	Execute(authorID, text string) (entity_message.Message, error)
}
