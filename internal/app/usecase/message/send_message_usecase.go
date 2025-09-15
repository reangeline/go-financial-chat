package message_usecase

import (
	"context"
	"time"

	contract_repository "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/message"
	contract_room "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/room"
	entity_message "github.com/reangeline/go-financial-chat/internal/domain/entity/message"

	contract_bot "github.com/reangeline/go-financial-chat/internal/domain/contract/bot"
	contract_job "github.com/reangeline/go-financial-chat/internal/domain/contract/job"
	pkg_entity "github.com/reangeline/go-financial-chat/pkg/entity"
)

type SendMessageUseCase struct {
	messageRepository contract_repository.MessageRepositoryInterface
	roomRepository    contract_room.RoomRepositoryInterface

	cmdDetector   contract_bot.CommandDetector
	botDispatcher contract_bot.BotDispatcher
}

func NewSendMessageUseCase(
	messageRepository contract_repository.MessageRepositoryInterface,
	roomRepository contract_room.RoomRepositoryInterface,
	opts ...func(*SendMessageUseCase),
) *SendMessageUseCase {
	uc := &SendMessageUseCase{
		messageRepository: messageRepository,
		roomRepository:    roomRepository,
	}
	for _, o := range opts {
		o(uc)
	}

	return uc
}

const DefaultRoomName = "general"

func WithCommandDetector(d contract_bot.CommandDetector) func(*SendMessageUseCase) {
	return func(uc *SendMessageUseCase) { uc.cmdDetector = d }
}
func WithBotDispatcher(d contract_bot.BotDispatcher) func(*SendMessageUseCase) {
	return func(uc *SendMessageUseCase) { uc.botDispatcher = d }
}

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

	if uc.cmdDetector != nil && uc.botDispatcher != nil {
		if ticker, ok := uc.cmdDetector.DetectStockCommand(msg.Text()); ok {
			job := contract_job.StockCommandJob{
				JobID:             pkg_entity.NewID().String(),
				RoomID:            msg.RoomID(),
				AuthorID:          msg.AuthorID(),
				OriginalMessageID: msg.ID(),
				Ticker:            ticker,
				CreatedAt:         time.Now().UTC(),
			}
			// não falha o envio se a fila estiver indisponível
			_ = uc.botDispatcher.EnqueueStockCommand(context.Background(), job)
		}
	}

	return msg, nil
}
