package contract_bot

// BotResponder coordena a resposta do bot (persistir + opcionalmente broadcast).
type BotResponder interface {
	Respond(roomID, botUserID, text string) (messageID string, err error)
}
