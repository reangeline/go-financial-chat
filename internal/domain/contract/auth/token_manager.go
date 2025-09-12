package contract_auth

import "time"

type Claims struct {
	Subject   string    // userID
	SessionID string    // sid
	ExpiresAt time.Time // exp
	IssuedAt  time.Time // iat
}

type TokenManager interface {
	IssueAccessToken(userID, sessionID string, ttl time.Duration, extra map[string]any) (string, time.Time, error)
	VerifyAccessToken(token string) (Claims, error)

	IssueRefreshToken(userID, sessionID string, ttl time.Duration, extra map[string]any) (string, time.Time, error)
	VerifyRefreshToken(token string) (Claims, error)
}
