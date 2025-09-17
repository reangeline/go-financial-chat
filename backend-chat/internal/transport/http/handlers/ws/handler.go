package ws

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	realtime "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/realtime"
	contract_repo_msg "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/message"
	contract_uc_msg "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/usecase/message"

	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/helpers"
)

type TokenValidator interface {
	ValidateAccess(token string) (userID string, err error)
}

type WSHandler struct {
	upgrader                realtime.Upgrader
	hub                     realtime.Hub
	listLastMessagesUseCase contract_uc_msg.ListLastMessagesUseCase
	tokenValidator          TokenValidator
}

func NewWSHandler(
	upgrader realtime.Upgrader,
	hub realtime.Hub,
	listLastMessagesUseCase contract_uc_msg.ListLastMessagesUseCase,
	tokenValidator TokenValidator,
) *WSHandler {
	return &WSHandler{
		upgrader:                upgrader,
		hub:                     hub,
		listLastMessagesUseCase: listLastMessagesUseCase,
		tokenValidator:          tokenValidator,
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

// payloads wire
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

	// -------- Auth: Authorization Bearer OU query ?token=/access_token= --------
	var token string
	if auth := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		token = strings.TrimSpace(auth[len("Bearer "):])
	}

	if token == "" {
		token = strings.TrimSpace(r.URL.Query().Get("token"))
	}

	if token == "" {
		token = strings.TrimSpace(r.URL.Query().Get("access_token"))
	}
	if token == "" {
		helpers.WriteJSON(w, http.StatusUnauthorized, errorResponse{Error: "token ausente"})
		return
	}

	userID, err := h.tokenValidator.ValidateAccess(token)
	if err != nil || strings.TrimSpace(userID) == "" {
		log.Printf("[ws] jwt validate error: %T %v", err, err)
		helpers.WriteJSON(w, http.StatusUnauthorized, errorResponse{Error: "token inválido"})
		return
	}

	// -------- Room --------
	roomID := strings.TrimSpace(r.URL.Query().Get("room_id"))
	if roomID == "" {
		roomID = "general"
	}

	// -------- Snapshot inicial (ainda HTTP; erros aqui respondem como HTTP) --------
	msgs, listErr := h.listLastMessagesUseCase.Execute(userID, roomID, 50)
	if listErr != nil {
		if listErr == contract_repo_msg.ErrUnauthorized {
			helpers.WriteJSON(w, http.StatusUnauthorized, errorResponse{Error: "usuário não autenticado"})
			return
		}
		if listErr == contract_uc_msg.ErrMessageNotFound {
			msgs = nil // sem mensagens
		}
		// outros erros: segue sem snapshot
	}

	// -------- Upgrade HTTP -> WS --------
	conn, err := h.upgrader.Upgrade(w, r)
	if err != nil {
		// ainda é HTTP aqui
		http.Error(w, "bad request: websocket upgrade failed", http.StatusBadRequest)
		return
	}

	// -------- Join no Hub (JÁ EM WS: não escreva HTTP) --------
	if err := h.hub.Join(roomID, userID, conn); err != nil {
		_ = conn.Close()
		return
	}

	fmt.Println("aquissss")

	// -------- Envia snapshot inicial (best-effort, via WS frame) --------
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
			_ = conn.Write(data) // ignore erro para não derrubar a sessão
		}
	}

	// A partir daqui, o Hub gerencia o ciclo de vida (reads/writes/ping/pong/leave).
}
