package handlers

import (
	"context"
	"encoding/json"
	"log"

	"github.com/reangeline/go-financial-chat/backend-chat/internal/app/dto"
	message_usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/message"
	contract_events "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/events"
	contract_queue "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/queue"
	contract_realtime "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/realtime"
)

type BotResultHandler struct {
	createBotMsgUC *message_usecase.CreateBotMessageUseCase
	hub            contract_realtime.Hub
}

func NewBotResultHandler(
	createBotMsgUC *message_usecase.CreateBotMessageUseCase,
	hub contract_realtime.Hub,
) *BotResultHandler {
	return &BotResultHandler{createBotMsgUC: createBotMsgUC, hub: hub}
}

func (h *BotResultHandler) Handle(ctx context.Context, ev contract_events.StockResultEvent) error {

	msg, err := h.createBotMsgUC.Execute(ev.RoomID, ev.BotUserID, ev.Text)
	if err != nil {
		return err
	}

	out := dto.MessageItemDTO{
		ID:       msg.ID(),
		AuthorID: &[]string{msg.AuthorID()}[0],
		RoomID:   msg.RoomID(),
		Text:     msg.Text(),
		Username: "bot-1",
	}

	payload, _ := json.Marshal(out)
	if err := h.hub.Publish(msg.RoomID(), payload); err != nil {
		log.Printf("bot-result: hub publish failed: %v", err)
	}

	return nil
}

var _ contract_queue.ResultHandler = (*BotResultHandler)(nil)
