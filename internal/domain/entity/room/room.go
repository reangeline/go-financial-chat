package chat

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrEmptyRoomID   = errors.New("chat id must not be empty")
	ErrEmptyRoomName = errors.New("chat name must not be empty")
	ErrCreatedAtZero = errors.New("createdAt must not be zero")
)

type Room struct {
	id        string
	name      string
	createdAt time.Time
}

func NewRoom(id, name string, createdAt time.Time) (Room, error) {
	id = strings.TrimSpace(id)
	name = strings.TrimSpace(name)

	if id == "" {
		return Room{}, ErrEmptyRoomID
	}
	if name == "" {
		return Room{}, ErrEmptyRoomName
	}
	if createdAt.IsZero() {
		return Room{}, ErrCreatedAtZero
	}
	return Room{id: id, name: name, createdAt: createdAt.UTC()}, nil
}

func (c Room) ID() string           { return c.id }
func (c Room) Name() string         { return c.name }
func (c Room) CreatedAt() time.Time { return c.createdAt }
