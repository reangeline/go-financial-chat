package chat

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrEmptyUserID  = errors.New("user id must not be empty")
	ErrJoinedAtZero = errors.New("joinedAt must not be zero")
	ErrInvalidRole  = errors.New("invalid member role")
)

type MemberRole string

const (
	RoleMember MemberRole = "member"
	RoleAdmin  MemberRole = "admin"
)

type Member struct {
	chatID   string
	userID   string
	role     MemberRole
	joinedAt time.Time
}

func NewMember(chatID, userID string, role MemberRole, joinedAt time.Time) (Member, error) {
	chatID = strings.TrimSpace(chatID)
	userID = strings.TrimSpace(userID)

	if chatID == "" {
		return Member{}, ErrEmptyRoomID
	}
	if userID == "" {
		return Member{}, ErrEmptyUserID
	}
	if joinedAt.IsZero() {
		return Member{}, ErrJoinedAtZero
	}
	if role != RoleMember && role != RoleAdmin {
		return Member{}, ErrInvalidRole
	}
	return Member{
		chatID:   chatID,
		userID:   userID,
		role:     role,
		joinedAt: joinedAt.UTC(),
	}, nil
}

func (m Member) ChatID() string      { return m.chatID }
func (m Member) UserID() string      { return m.userID }
func (m Member) Role() MemberRole    { return m.role }
func (m Member) JoinedAt() time.Time { return m.joinedAt }
