package contract_auth

import "time"

type SessionInterface struct {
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

type SessionStoreInterface interface {
	Create(s SessionInterface) error
	Get(sessionID string) (SessionInterface, error)
	Update(s SessionInterface) error
	Revoke(sessionID string) error
}
