package contract_bot

// MessageWriter grava a resposta do bot como uma nova mensagem
// e (idealmente) publica no Hub para realtime.
type MessageWriter interface {
	// Write persiste a mensagem do bot na room e dispara broadcast.
	// Retorna o ID da mensagem criada.
	Write(roomID, botUserID, text string) (messageID string, err error)
}
