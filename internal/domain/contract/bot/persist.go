package contract_bot

import entity_message "github.com/reangeline/go-financial-chat/internal/domain/entity/message"

// MessagePersister salva a mensagem do bot.
type MessagePersister interface {
	// Save salva e retorna a entidade criada.
	Save(roomID, botUserID, text string) (entity_message.Message, error)
}
