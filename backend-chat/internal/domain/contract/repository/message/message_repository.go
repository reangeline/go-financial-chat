package contract_repository

import (
	"errors"

	entity_message "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/message"
)

var ErrUnauthorized = errors.New("usuário não autenticado")

type MessageRepositoryInterface interface {
	Save(entity_message.Message) error
	FindLastByRoom(roomID string, limit int) ([]entity_message.Message, error)
}
