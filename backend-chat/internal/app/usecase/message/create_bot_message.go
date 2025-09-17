package message_usecase

import (
	contract_repo_msg "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/message"
	contract_repo_room "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/room"
	entity_message "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/message"
)

// CreateBotMessageUseCase persiste a resposta do bot como mensagem (autor = BotUserID).
type CreateBotMessageUseCase struct {
	msgRepo  contract_repo_msg.MessageRepositoryInterface
	roomRepo contract_repo_room.RoomRepositoryInterface
}

func NewCreateBotMessageUseCase(
	msgRepo contract_repo_msg.MessageRepositoryInterface,
	roomRepo contract_repo_room.RoomRepositoryInterface,
) *CreateBotMessageUseCase {
	return &CreateBotMessageUseCase{msgRepo: msgRepo, roomRepo: roomRepo}
}

func (uc *CreateBotMessageUseCase) Execute(roomID, botUserID, text string) (entity_message.Message, error) {
	msg, err := entity_message.NewMessage(botUserID, roomID, text)
	if err != nil {
		return entity_message.Message{}, err
	}

	if err := uc.msgRepo.Save(msg); err != nil {
		return entity_message.Message{}, err
	}
	return msg, nil
}
