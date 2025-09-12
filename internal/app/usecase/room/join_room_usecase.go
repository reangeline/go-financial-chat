package room

import (
	"context"
	"errors"
	"sort"

	"github.com/reangeline/go-financial-chat/internal/app/dto"

	contract_repository_message "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/message"
	contract_repository_room "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/room"
	entity_message "github.com/reangeline/go-financial-chat/internal/domain/entity/message"
)

type JoinRoomUseCase struct {
	roomRepository     contract_repository_room.RoomRepository
	messagesRepository contract_repository_message.MessageRepository
}

func NewJoinRoomUseCase(
	roomRepository contract_repository_room.RoomRepository,
	messagesRepository contract_repository_message.MessageRepository,
) *JoinRoomUseCase {
	return &JoinRoomUseCase{
		roomRepository:     roomRepository,
		messagesRepository: messagesRepository,
	}
}

const (
	DefaultHistoryLimit = 50
	MaxHistoryLimit     = 50
)

var (
	ErrChatNotFound = errors.New("chat not found")
	ErrNotMember    = errors.New("user is not a member of this chat")
)

func (uc *JoinRoomUseCase) Execute(ctx context.Context, in dto.JoinInput) (dto.JoinOutput, error) {
	c, err := uc.roomRepository.Get(ctx, in.ChatID)
	if err != nil {
		return dto.JoinOutput{}, err
	}
	if c.ID() == "" {
		return dto.JoinOutput{}, ErrChatNotFound
	}

	// 2) membership
	ok, err := uc.roomRepository.IsMember(ctx, in.ChatID, in.UserID)
	if err != nil {
		return dto.JoinOutput{}, err
	}
	if !ok {
		return dto.JoinOutput{}, ErrNotMember
	}

	// 3) calcular limite (default/max)
	limit := in.Limit
	if limit <= 0 {
		limit = DefaultHistoryLimit
	}
	if limit > MaxHistoryLimit {
		limit = MaxHistoryLimit
	}

	// 4) carregar histórico (últimas N ou antes de um cursor)
	var list []entity_message.Message
	if in.Before == "" {
		list, err = uc.messagesRepository.ListRecent(ctx, in.ChatID, limit)
	} else {
		list, err = uc.messagesRepository.ListBeforeID(ctx, in.ChatID, in.Before, limit)
	}
	if err != nil {
		return dto.JoinOutput{}, err
	}

	// 5) garantir ordenação ASC por CreatedAt para envio ao cliente
	sort.Slice(list, func(i, j int) bool { return list[i].CreatedAt().Before(list[j].CreatedAt()) })

	// 6) mapear para MessageView
	out := dto.JoinOutput{
		ChatID:  in.ChatID,
		History: make([]dto.MessageView, 0, len(list)),
	}
	for _, m := range list {
		out.History = append(out.History, dto.MessageView{
			ID:          m.ID(),
			ChatID:      m.ChatID(),
			SenderID:    m.SenderID(),
			SenderIsBot: m.SenderIsBot(),
			Content:     m.Content().String(),
			CreatedAt:   m.CreatedAt(),
		})
	}

	// 7) (opcional) cursor de continuação
	// if len(out.History) > 0 { out.NextCursor = out.History[0].ID /* ou o último, depende da sua paginação */ }

	return out, nil
}
