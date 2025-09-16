package message_usecase

import (
	contract_repository "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/message"
	entity_message "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/message"
)

type ListLastMessagesUseCase struct {
	messageRepository contract_repository.MessageRepositoryInterface
}

func NewListLastMessagesUseCase(
	messageRepository contract_repository.MessageRepositoryInterface,
) *ListLastMessagesUseCase {
	return &ListLastMessagesUseCase{
		messageRepository: messageRepository,
	}
}

// Execute retorna as últimas N mensagens de uma sala (ordenadas DESC no repo).
// Se limit <= 0, assume 50 como padrão.
func (uc *ListLastMessagesUseCase) Execute(authorID, roomID string, limit int) ([]entity_message.Message, error) {
	if authorID == "" {
		return nil, contract_repository.ErrUnauthorized
	}

	if limit <= 0 {
		limit = 50
	}

	return uc.messageRepository.FindLastByRoom(roomID, limit)
}
