package message_usecase

import (
	"context"
	"strings"
	"time"

	pkg_entity "github.com/reangeline/go-financial-chat/backend-chat/pkg/entity"

	contract_job "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/job"
	contract_queue "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/queue"
	contract_repository "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/message"
	contract_room "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/room"
	entity_message "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/message"
)

type SendMessageUseCase struct {
	messageRepository contract_repository.MessageRepositoryInterface
	roomRepository    contract_room.RoomRepositoryInterface
	producer          contract_queue.Producer
}

func NewSendMessageUseCase(
	messageRepository contract_repository.MessageRepositoryInterface,
	roomRepository contract_room.RoomRepositoryInterface,
	producer contract_queue.Producer,

) *SendMessageUseCase {
	uc := &SendMessageUseCase{
		messageRepository: messageRepository,
		roomRepository:    roomRepository,
		producer:          producer,
	}

	return uc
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

	if ticker, ok := parseStockCommand(text); ok {
		job := contract_job.StockCommandJob{
			JobID:             pkg_entity.NewID().String(),
			RoomID:            room.ID(),
			AuthorID:          authorID,
			OriginalMessageID: msg.ID(), // para o bot correlacionar
			Ticker:            ticker,   // normalizado
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := uc.producer.PublishStockCommand(ctx, job); err != nil {
			return entity_message.Message{}, err
		}
	}

	return msg, nil
}

func parseStockCommand(text string) (string, bool) {
	s := strings.TrimSpace(text)
	if !strings.HasPrefix(strings.ToLower(s), "/stock=") {
		return "", false
	}
	parts := strings.SplitN(s, "=", 2)
	if len(parts) != 2 {
		return "", false
	}
	t := strings.TrimSpace(parts[1])
	if t == "" {
		return "", false
	}
	// Normalização simples; ajuste se quiser regras mais estritas
	t = strings.ToUpper(t)
	return t, true
}
