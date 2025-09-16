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
	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/helpers"
	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/middleware"
)

type wsMessagePayload struct {
	Type     string `json:"type"` // "message"
	ID       string `json:"id"`
	AuthorID string `json:"author_id"`
	RoomID   string `json:"room_id"`
	Text     string `json:"text"`
}

type MessageHandler struct {
	sendMessageUseCase      contract_usecase.SendMessageUseCase
	listLastMessagesUseCase contract_usecase.ListLastMessagesUseCase
	hub                     realtime.Hub // <-- novo

}

func NewMessageHandler(
	sendMessageUseCase contract_usecase.SendMessageUseCase,
	listLastMessagesUseCase contract_usecase.ListLastMessagesUseCase,
	hub realtime.Hub, // <-- novo
) *MessageHandler {
	return &MessageHandler{
		sendMessageUseCase:      sendMessageUseCase,
		listLastMessagesUseCase: listLastMessagesUseCase,
		hub:                     hub,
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

	// Monta saída
	out := dto.SendMessageOutputDTO{
		ID:       msg.ID(),
		AuthorID: msg.AuthorID(),
		RoomID:   msg.RoomID(),
		Text:     msg.Text(),
	}

	payload := wsMessagePayload{
		Type:     "message",
		ID:       out.ID,
		AuthorID: out.AuthorID,
		RoomID:   out.RoomID, // ex.: "general"
		Text:     out.Text,
	}

	if data, err := json.Marshal(payload); err == nil {
		// não falhe a requisição se o publish der erro — o dado já foi persistido
		_ = h.hub.Publish(out.RoomID, data)
	}

	// Location opcional
	w.Header().Set("Location", "/messages/"+out.ID)
	helpers.WriteJSON(w, http.StatusCreated, out)
}

// SendMessage recebe o texto da mensagem, resolve a room default via usecase e persiste.
// Requer que o ID do usuário já autenticado esteja disponível (header "X-User-ID" por enquanto).
func (h *MessageHandler) ListLastMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Auth provisória via header
	// authorID := strings.TrimSpace(r.Header.Get("X-User-ID"))

	authorID := middleware.UserIDFromContext(r)
	fmt.Println("ListLastMessages authorID:", authorID)

	if authorID == "" {
		helpers.WriteJSON(w, http.StatusUnauthorized, errorResponse{Error: "usuário não autenticado"})
		return
	}

	q := r.URL.Query()
	roomID := strings.TrimSpace(q.Get("room_id"))
	if roomID == "" {
		roomID = defaultRoomID // default
	}

	limit := defaultLimit
	if s := strings.TrimSpace(q.Get("limit")); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			limit = n
			if limit > maxLimit { // guard-rail opcional
				limit = maxLimit
			}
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
		var authorPtr *string
		if id := strings.TrimSpace(m.AuthorID()); id != "" {
			authorPtr = &id
		}
		out.Messages = append(out.Messages, dto.MessageItemDTO{
			ID:       m.ID(),
			AuthorID: authorPtr,
			RoomID:   m.RoomID(),
			Text:     m.Text(),
		})
	}

	helpers.WriteJSON(w, http.StatusOK, out)
}
