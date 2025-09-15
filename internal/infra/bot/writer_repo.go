package bot

import (
	"encoding/json"
	"strings"

	contract_bot "github.com/reangeline/go-financial-chat/internal/domain/contract/bot"
	contract_realtime "github.com/reangeline/go-financial-chat/internal/domain/contract/realtime"
	contract_repo_msg "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/message"
	entity_message "github.com/reangeline/go-financial-chat/internal/domain/entity/message"
)

type RepoMessageWriter struct {
	msgRepo contract_repo_msg.MessageRepositoryInterface
	hub     contract_realtime.Hub // pode ser nil (worker em outro processo)
}

func NewRepoMessageWriter(repo contract_repo_msg.MessageRepositoryInterface, hub contract_realtime.Hub) contract_bot.MessageWriter {
	return &RepoMessageWriter{msgRepo: repo, hub: hub}
}

func (w *RepoMessageWriter) Write(roomID, botUserID, text string) (string, error) {
	msg, err := entity_message.NewMessage(strings.TrimSpace(botUserID), strings.TrimSpace(roomID), text)
	if err != nil {
		return "", err
	}
	if err := w.msgRepo.Save(msg); err != nil {
		return "", err
	}
	// Broadcast opcional (se o worker estiver no mesmo processo do app)
	if w.hub != nil {
		// cria um formato "wire" para não expor direto a entidade
		wire := struct {
			Type     string  `json:"type"`
			ID       string  `json:"id"`
			AuthorID *string `json:"author_id,omitempty"`
			RoomID   string  `json:"room_id"`
			Text     string  `json:"text"`
		}{
			Type:   "message",
			ID:     msg.ID(),
			RoomID: msg.RoomID(),
			Text:   msg.Text(),
		}
		if s := strings.TrimSpace(msg.AuthorID()); s != "" {
			wire.AuthorID = &s
		}

		if data, err := json.Marshal(wire); err == nil {
			_ = w.hub.Publish(msg.RoomID(), data)
		}
	}

	return msg.ID(), nil
}

var _ contract_bot.MessageWriter = (*RepoMessageWriter)(nil)
