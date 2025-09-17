package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/reangeline/go-financial-chat/backend-chat/internal/app/dto"
	realtime "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/realtime"
	contract_repository "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/message"
	contract_usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/usecase/message"
	contract_usecase_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/usecase/user"
	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/helpers"
	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/middleware"
)

type wsMessagePayload struct {
	Type     string `json:"type"` // "message"
	ID       string `json:"id"`
	AuthorID string `json:"author_id"`
	RoomID   string `json:"room_id"`
	Text     string `json:"text"`
	Username string `json:"username"`
}

type MessageHandler struct {
	sendMessageUseCase      contract_usecase.SendMessageUseCase
	listLastMessagesUseCase contract_usecase.ListLastMessagesUseCase
	hub                     realtime.Hub
	findUserByIdNameUseCase contract_usecase_user.FindUserByIdNameUseCase
}

func NewMessageHandler(
	sendMessageUseCase contract_usecase.SendMessageUseCase,
	listLastMessagesUseCase contract_usecase.ListLastMessagesUseCase,
	hub realtime.Hub, // <-- novo
	findUserByIdNameUseCase contract_usecase_user.FindUserByIdNameUseCase,

) *MessageHandler {
	return &MessageHandler{
		sendMessageUseCase:      sendMessageUseCase,
		listLastMessagesUseCase: listLastMessagesUseCase,
		hub:                     hub,
		findUserByIdNameUseCase: findUserByIdNameUseCase,
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

const (
	defaultRoomID = "general"
	maxLimit      = 200
	defaultLimit  = 50
)

func (h *MessageHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Identidade do usuário autenticado
	// TODO: substituir por middleware de auth que injete no contexto.
	// authorID := strings.TrimSpace(r.Header.Get("X-User-ID"))
	authorID := middleware.UserIDFromContext(r)
	if authorID == "" {
		helpers.WriteJSON(w, http.StatusUnauthorized, errorResponse{Error: "usuário não autenticado"})
		return
	}

	// Protege contra payloads muito grandes
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	// Parse do body
	var input dto.SendMessageInputDTO
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&input); err != nil {
		helpers.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: helpers.ParseJSONErr(err)})
		return
	}

	if strings.TrimSpace(input.Text) == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: "texto da mensagem é obrigatório"})
		return
	}

	// Executa UC
	msg, err := h.sendMessageUseCase.Execute(authorID, input.Text)
	if err != nil {
		fmt.Println("erro ao enviar mensagem:", err)
		helpers.WriteJSON(w, http.StatusInternalServerError, errorResponse{Error: "erro ao enviar mensagem"})
		return
	}

	user, err := h.findUserByIdNameUseCase.Execute(authorID)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, errorResponse{Error: "user not found"})
		return
	}

	// Monta saída
	out := dto.SendMessageOutputDTO{
		ID:       msg.ID(),
		AuthorID: msg.AuthorID(),
		RoomID:   msg.RoomID(),
		Text:     msg.Text(),
		Username: user.UserName(),
	}

	payload := wsMessagePayload{
		Type:     "message",
		ID:       out.ID,
		AuthorID: out.AuthorID,
		RoomID:   out.RoomID,
		Text:     out.Text,
		Username: out.Username,
	}

	if data, err := json.Marshal(payload); err == nil {
		_ = h.hub.Publish(out.RoomID, data)
	}

	w.Header().Set("Location", "/messages/"+out.ID)
	helpers.WriteJSON(w, http.StatusCreated, out)
}

func (h *MessageHandler) ListLastMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	authorID := middleware.UserIDFromContext(r)

	if authorID == "" {
		helpers.WriteJSON(w, http.StatusUnauthorized, errorResponse{Error: "usuário não autenticado"})
		return
	}

	q := r.URL.Query()
	roomID := strings.TrimSpace(q.Get("room_id"))
	if roomID == "" {
		roomID = defaultRoomID
	}

	limit := defaultLimit
	if s := strings.TrimSpace(q.Get("limit")); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			limit = min(n, maxLimit)
		} else {
			helpers.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: "limit inválido"})
			return
		}
	}

	msgs, err := h.listLastMessagesUseCase.Execute(authorID, roomID, limit)
	if err != nil {
		if errors.Is(err, contract_repository.ErrUnauthorized) {
			helpers.WriteJSON(w, http.StatusUnauthorized, errorResponse{Error: "usuário não autenticado"})
			return
		}
		if errors.Is(err, contract_usecase.ErrMessageNotFound) {
			helpers.WriteJSON(w, http.StatusOK, dto.ListLastMessagesOutputDTO{Messages: []dto.MessageItemDTO{}})
			return
		}
		helpers.WriteJSON(w, http.StatusInternalServerError, errorResponse{Error: "erro ao listar mensagens"})
		return
	}

	out := dto.ListLastMessagesOutputDTO{Messages: make([]dto.MessageItemDTO, 0, len(msgs))}

	for _, m := range msgs {
		user, err := h.findUserByIdNameUseCase.Execute(m.AuthorID())
		if err != nil {
			helpers.WriteJSON(w, http.StatusInternalServerError, errorResponse{Error: "user not found"})
			return
		}

		var authorPtr *string
		if id := strings.TrimSpace(m.AuthorID()); id != "" {
			authorPtr = &id
		}

		out.Messages = append(out.Messages, dto.MessageItemDTO{
			ID:       m.ID(),
			AuthorID: authorPtr,
			RoomID:   m.RoomID(),
			Text:     m.Text(),
			Username: user.UserName(),
		})
	}

	helpers.WriteJSON(w, http.StatusOK, out)
}
