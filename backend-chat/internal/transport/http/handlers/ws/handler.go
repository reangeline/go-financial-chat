package ws

import (
	"encoding/json"
	"net/http"
	"strings"

	realtime "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/realtime"
	contract_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/message"
	contract "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/usecase/message"

	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/helpers"
	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/middleware"
)

type WSHandler struct {
	upgrader                realtime.Upgrader
	hub                     realtime.Hub
	listLastMessagesUseCase contract.ListLastMessagesUseCase
}

func NewWSHandler(
	upgrader realtime.Upgrader,
	hub realtime.Hub,
	listLastMessagesUseCase contract.ListLastMessagesUseCase,
) *WSHandler {
	return &WSHandler{
		upgrader:                upgrader,
		hub:                     hub,
		listLastMessagesUseCase: listLastMessagesUseCase,
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

// payloads “wire”
type snapshotPayload struct {
	Type     string            `json:"type"` // "snapshot"
	Messages []messageWireItem `json:"messages"`
}
type messageWireItem struct {
	ID       string  `json:"id"`
	AuthorID *string `json:"author_id,omitempty"`
	RoomID   string  `json:"room_id"`
	Text     string  `json:"text"`
}

// Upgrade realiza o handshake HTTP → WS, registra no hub e envia snapshot inicial.
func (h *WSHandler) Upgrade(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	//
	// userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
	userID := middleware.UserIDFromContext(r)

	if userID == "" {
		helpers.WriteJSON(w, http.StatusUnauthorized, errorResponse{Error: "usuário não autenticado"})
		return
	}

	roomID := strings.TrimSpace(r.URL.Query().Get("room_id"))
	if roomID == "" {
		roomID = "general"
	}

	// 1) Busca as últimas 50 (antes do upgrade; ainda estamos em HTTP)
	msgs, err := h.listLastMessagesUseCase.Execute(userID, roomID, 50)
	// Trata erros do UC: 401 volta erro; “sem mensagens” vira lista vazia; outros ignoramos
	if err != nil {
		if err == contract_user.ErrUnauthorized {
			helpers.WriteJSON(w, http.StatusUnauthorized, errorResponse{Error: "usuário não autenticado"})
			return
		}
		if err == contract.ErrMessageNotFound {
			msgs = nil // lista vazia
		}
		// outros erros: segue sem snapshot (msgs=nil)
	}

	// 2) Faz o upgrade
	conn, err := h.upgrader.Upgrade(w, r)
	if err != nil {
		helpers.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: "falha no upgrade websocket"})
		return
	}

	// 3) Registra no hub
	if err := h.hub.Join(roomID, userID, conn); err != nil {
		_ = conn.Close()
		helpers.WriteJSON(w, http.StatusInternalServerError, errorResponse{Error: "falha ao ingressar na sala"})
		return
	}

	// 4) Envia snapshot inicial (não derruba a conexão se der erro de write)
	if msgs != nil {
		wire := make([]messageWireItem, 0, len(msgs))
		for _, m := range msgs {
			var aid *string
			if id := strings.TrimSpace(m.AuthorID()); id != "" {
				aid = &id
			}
			wire = append(wire, messageWireItem{
				ID:       m.ID(),
				AuthorID: aid,
				RoomID:   m.RoomID(),
				Text:     m.Text(),
			})
		}
		payload := snapshotPayload{Type: "snapshot", Messages: wire}
		if data, err := json.Marshal(payload); err == nil {
			_ = conn.Write(data) // ignore erro de write aqui para não encerrar a sessão
		}
	}

	// A partir daqui, o Hub gerencia a conexão (ping/pong, leaves, etc).
}
