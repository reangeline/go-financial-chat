package bot

import contract_bot "github.com/reangeline/go-financial-chat/internal/domain/contract/bot"

type DefaultResponder struct {
	persister   contract_bot.MessagePersister
	broadcaster contract_bot.Broadcaster // pode ser nil
}

func NewDefaultResponder(p contract_bot.MessagePersister, b contract_bot.Broadcaster) contract_bot.BotResponder {
	return &DefaultResponder{persister: p, broadcaster: b}
}

func (r *DefaultResponder) Respond(roomID, botUserID, text string) (string, error) {
	msg, err := r.persister.Save(roomID, botUserID, text)
	if err != nil {
		return "", err
	}
	if r.broadcaster != nil {
		_ = r.broadcaster.Broadcast(msg) // erro de broadcast não derruba
	}
	return msg.ID(), nil
}
