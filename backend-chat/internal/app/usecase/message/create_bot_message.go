package message_usecase

import (
	"fmt"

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

// Execute cria a mensagem do bot na room indicada.
func (uc *CreateBotMessageUseCase) Execute(roomID, botUserID, text string) (entity_message.Message, error) {
	// Se você quiser validar room, pode buscar por ID/Name aqui.
	// No fluxo atual já recebemos roomID válido.

	fmt.Println("abc", botUserID, "xxxxxxx")

	msg, err := entity_message.NewMessage(botUserID, roomID, text)
	if err != nil {
		fmt.Println("caiu aqui", err, botUserID)

		return entity_message.Message{}, err
	}

	if err := uc.msgRepo.Save(msg); err != nil {
		return entity_message.Message{}, err
	}
	return msg, nil
}
