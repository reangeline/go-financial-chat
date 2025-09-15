package bot

import (
	"encoding/json"
	"strings"

	contract_bot "github.com/reangeline/go-financial-chat/internal/domain/contract/bot"
	contract_realtime "github.com/reangeline/go-financial-chat/internal/domain/contract/realtime"
	entity_message "github.com/reangeline/go-financial-chat/internal/domain/entity/message"
)

type HubBroadcaster struct{ hub contract_realtime.Hub }

func NewHubBroadcaster(h contract_realtime.Hub) contract_bot.Broadcaster {
	return &HubBroadcaster{hub: h}
}

func (b *HubBroadcaster) Broadcast(msg entity_message.Message) error {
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
	data, err := json.Marshal(wire)
	if err != nil {
		return err
	}
	return b.hub.Publish(msg.RoomID(), data)
}
