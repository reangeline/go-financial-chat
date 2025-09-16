package entity

import (
	"errors"
	"strings"
	"time"

	pkg_entity "github.com/reangeline/go-financial-chat/backend-chat/pkg/entity"
)

var (
	ErrInvalidMessageID   = errors.New("invalid message id")
	ErrInvalidMessageText = errors.New("invalid message text")
	ErrInvalidAuthorID    = errors.New("invalid author id")
	ErrCreatedAtNil       = errors.New("created_at is nil")
)

type Message struct {
	id        string
	authorID  string
	roomID    string
	text      string
	createdAt *time.Time
}

func (m *Message) SetCreatedAt(t time.Time) {
	m.createdAt = &t
}

func (m *Message) SetID(id string) error {
	if strings.TrimSpace(id) == "" {
		return ErrInvalidMessageID
	}
	m.id = id
	return nil
}

func (m Message) ID() string            { return m.id }
func (m Message) AuthorID() string      { return m.authorID }
func (m Message) RoomID() string        { return m.roomID }
func (m Message) Text() string          { return m.text }
func (m Message) CreatedAt() *time.Time { return m.createdAt }

func NewMessage(authorID, roomID, text string) (Message, error) {
	if strings.TrimSpace(authorID) == "" {
		return Message{}, ErrInvalidAuthorID
	}
	if err := validateMessageText(text); err != nil {
		return Message{}, err
	}

	return Message{
		id:        pkg_entity.NewID().String(),
		authorID:  authorID,
		roomID:    roomID,
		text:      text,
		createdAt: nil,
	}, nil
}

func validateMessageText(text string) error {
	t := strings.TrimSpace(text)
	if t == "" {
		return ErrInvalidMessageText
	}
	return nil
}
