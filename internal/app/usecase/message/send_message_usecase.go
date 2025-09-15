package message_usecase

import (
	contract_repository "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/message"
	contract_room "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/room"
	entity_message "github.com/reangeline/go-financial-chat/internal/domain/entity/message"
)

type SendMessageUseCase struct {
	messageRepository contract_repository.MessageRepositoryInterface
	roomRepository    contract_room.RoomRepositoryInterface
}

func NewSendMessageUseCase(
	messageRepository contract_repository.MessageRepositoryInterface,
	roomRepository contract_room.RoomRepositoryInterface,
) *SendMessageUseCase {
	return &SendMessageUseCase{
		messageRepository: messageRepository,
		roomRepository:    roomRepository,
	}
}

const DefaultRoomName = "general"

func (uc *SendMessageUseCase) Execute(authorID, text string) (entity_message.Message, error) {

	room, err := uc.roomRepository.FindByName(DefaultRoomName)
	if err != nil {
		return entity_message.Message{}, err
	}

	msg, err := entity_message.NewMessage(authorID, room.ID(), text)
	if err != nil {
		return entity_message.Message{}, err
	}

	if err := uc.messageRepository.Save(msg); err != nil {
		return entity_message.Message{}, err
	}

	return msg, nil
}
