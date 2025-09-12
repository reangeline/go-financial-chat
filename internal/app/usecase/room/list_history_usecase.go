package room

import (
	"context"
	"sort"

	"github.com/reangeline/go-financial-chat/internal/app/dto"

	contract_repository_message "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/message"
	contract_repository_room "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/room"
	entity_message "github.com/reangeline/go-financial-chat/internal/domain/entity/message"
)

type ListHistoryUseCase struct {
	roomRepository     contract_repository_room.RoomRepository
	messagesRepository contract_repository_message.MessageRepository
}

func NewListHistoryUseCase(
	roomRepository contract_repository_room.RoomRepository,
	messagesRepository contract_repository_message.MessageRepository,
) *JoinRoomUseCase {
	return &JoinRoomUseCase{
		roomRepository:     roomRepository,
		messagesRepository: messagesRepository,
	}
}

func (uc *ListHistoryUseCase) Execute(ctx context.Context, in dto.ListHistoryInput) (dto.ListHistoryOutput, error) {
	// validar membership
	ok, err := uc.roomRepository.IsMember(ctx, in.ChatID, in.UserID)
	if err != nil {
		return dto.ListHistoryOutput{}, err
	}
	if !ok {
		return dto.ListHistoryOutput{}, ErrNotMember
	}

	limit := in.Limit
	if limit == 0 {
		limit = DefaultHistoryLimit
	}
	limit = clamp(limit, 1, MaxHistoryLimit)

	var list []entity_message.Message
	if in.Before == "" {
		list, err = uc.messagesRepository.ListRecent(ctx, in.ChatID, limit+1) // pegar 1 extra pra HasMore
	} else {
		list, err = uc.messagesRepository.ListBeforeID(ctx, in.ChatID, in.Before, limit+1)
	}
	if err != nil {
		return dto.ListHistoryOutput{}, err
	}

	// ordenar ASC
	sort.Slice(list, func(i, j int) bool { return list[i].CreatedAt().Before(list[j].CreatedAt()) })

	out := dto.ListHistoryOutput{Messages: make([]dto.MessageView, 0, min(limit, len(list)))}
	for i := 0; i < min(limit, len(list)); i++ {
		out.Messages = append(out.Messages, uc.toView(list[i]))
	}
	out.HasMore = len(list) > limit
	if out.HasMore {
		// cursor simples = último id retornado
		out.NextCursor = out.Messages[len(out.Messages)-1].ID
	}
	return out, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (uc *ListHistoryUseCase) toView(m entity_message.Message) dto.MessageView {
	return dto.MessageView{
		ID:          m.ID(),
		ChatID:      m.ChatID(),
		SenderID:    m.SenderID(),
		SenderIsBot: m.SenderIsBot(),
		Content:     m.Content().String(),
		CreatedAt:   m.CreatedAt(),
	}
}

func clamp(n, min, max int) int {
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}
