package handlers

import (
	"context"
	"encoding/json"
	"fmt"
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
	// 1) Persiste a mensagem do bot

	msg, err := h.createBotMsgUC.Execute(ev.RoomID, ev.BotUserID, ev.Text)
	if err != nil {
		return err
	}

	// 2) Broadcast para a room via WS Hub
	out := dto.MessageItemDTO{
		ID:       msg.ID(),
		AuthorID: &[]string{msg.AuthorID()}[0],
		RoomID:   msg.RoomID(),
		Text:     msg.Text(),
	}

	fmt.Println(out)

	payload, _ := json.Marshal(out)
	if err := h.hub.Publish(msg.RoomID(), payload); err != nil {
		// Não falha o consumo se o broadcast cair; só loga
		log.Printf("bot-result: hub publish failed: %v", err)
	}

	return nil
}

// garanta que implementa a interface
var _ contract_queue.ResultHandler = (*BotResultHandler)(nil)
