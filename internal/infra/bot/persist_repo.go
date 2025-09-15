package bot

import (
	"strings"

	contract_bot "github.com/reangeline/go-financial-chat/internal/domain/contract/bot"
	contract_repo_msg "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/message"
	entity_message "github.com/reangeline/go-financial-chat/internal/domain/entity/message"
)

type RepoPersister struct {
	msgRepo contract_repo_msg.MessageRepositoryInterface
}

func NewRepoPersister(repo contract_repo_msg.MessageRepositoryInterface) contract_bot.MessagePersister {
	return &RepoPersister{msgRepo: repo}
}

func (p *RepoPersister) Save(roomID, botUserID, text string) (entity_message.Message, error) {
	msg, err := entity_message.NewMessage(strings.TrimSpace(botUserID), strings.TrimSpace(roomID), text)
	if err != nil {
		return entity_message.Message{}, err
	}
	if err := p.msgRepo.Save(msg); err != nil {
		return entity_message.Message{}, err
	}
	return msg, nil
}
