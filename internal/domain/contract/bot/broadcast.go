package contract_bot

import entity_message "github.com/reangeline/go-financial-chat/internal/domain/entity/message"

// Broadcaster publica a mensagem em algum canal de realtime/evento.
type Broadcaster interface {
	// Broadcast publica a mensagem (ex.: WS Hub, Rabbit, etc.).
	Broadcast(msg entity_message.Message) error
}
