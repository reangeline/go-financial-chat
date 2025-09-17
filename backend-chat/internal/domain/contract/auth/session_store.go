package contract_auth

import "time"

type Session struct {
	ID          string
	IDUser      string
	RefreshHash string
	ExpiresAt   time.Time
	RevokedAt   *time.Time
	CreatedAt   time.Time
	LastUsedAt  time.Time
	UserAgent   string
	IP          string
}

type SessionStore interface {
	Create(s Session) error
	Get(sessionID string) (Session, error)
	Update(s Session) error
	Revoke(sessionID string) error
}
