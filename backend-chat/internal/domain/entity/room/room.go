package entity

import (
	"errors"
	"strings"
	"time"

	pkg_entity "github.com/reangeline/go-financial-chat/backend-chat/pkg/entity"
)

var (
	ErrInvalidRoomID   = errors.New("invalid room id")
	ErrInvalidRoomName = errors.New("invalid room name")
	ErrCreatedAtNil    = errors.New("created_at is nil")
)

type Room struct {
	id        string
	name      string
	createdAt *time.Time
}

// ---------- Setters ----------

func (r *Room) SetID(id string) error {
	if strings.TrimSpace(id) == "" {
		return ErrInvalidRoomID
	}
	r.id = id
	return nil
}

func (r *Room) SetCreatedAt(t time.Time) {
	r.createdAt = &t
}

func (r Room) ID() string            { return r.id }
func (r Room) Name() string          { return r.name }
func (r Room) CreatedAt() *time.Time { return r.createdAt }

func NewRoom(name string) (Room, error) {
	if err := validateRoomName(name); err != nil {
		return Room{}, err
	}

	return Room{
		id:        pkg_entity.NewID().String(),
		name:      strings.TrimSpace(name),
		createdAt: nil,
	}, nil
}

// ---------- Validators ----------

func validateRoomName(name string) error {
	n := strings.TrimSpace(name)
	if n == "" {
		return ErrInvalidRoomName
	}
	return nil
}
