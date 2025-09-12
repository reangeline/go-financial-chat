package message

import (
	"errors"
	"time"
)

var (
	ErrEmptyMessageID = errors.New("message id must not be empty")
	ErrEmptyChatID    = errors.New("chat id must not be empty")
	ErrEmptySenderID  = errors.New("sender id must not be empty (unless bot)")
	ErrCreatedAtZero  = errors.New("createdAt must not be zero")
)

// Message é imutável após criação (sem edição/remoção aqui).
// Para “mensagem do bot”, use senderIsBot=true e um senderID reservado (ex.: "BOT").
type Message struct {
	id          string
	chatID      string
	senderID    string
	senderIsBot bool
	content     Content
	createdAt   time.Time
}

func NewMessage(id, chatID, senderID string, senderIsBot bool, content Content, createdAt time.Time) (Message, error) {
	if id == "" {
		return Message{}, ErrEmptyMessageID
	}
	if chatID == "" {
		return Message{}, ErrEmptyChatID
	}
	if !senderIsBot && senderID == "" {
		return Message{}, ErrEmptySenderID
	}
	if createdAt.IsZero() {
		return Message{}, ErrCreatedAtZero
	}
	return Message{
		id:          id,
		chatID:      chatID,
		senderID:    senderID,
		senderIsBot: senderIsBot,
		content:     content,
		createdAt:   createdAt.UTC(),
	}, nil
}

func (m Message) ID() string           { return m.id }
func (m Message) ChatID() string       { return m.chatID }
func (m Message) SenderID() string     { return m.senderID }
func (m Message) SenderIsBot() bool    { return m.senderIsBot }
func (m Message) Content() Content     { return m.content }
func (m Message) CreatedAt() time.Time { return m.createdAt }
