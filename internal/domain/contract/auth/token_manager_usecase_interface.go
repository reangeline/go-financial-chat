package contract_auth

import "time"

type ClaimsInterface struct {
	Subject   string    // userID
	SessionID string    // sid
	ExpiresAt time.Time // exp
	IssuedAt  time.Time // iat
}

type TokenManagerInterface interface {
	IssueAccessToken(userID, sessionID string, ttl time.Duration, extra map[string]any) (string, time.Time, error)
	VerifyAccessToken(token string) (ClaimsInterface, error)
	IssueRefreshToken(userID, sessionID string, ttl time.Duration, extra map[string]any) (string, time.Time, error)
	VerifyRefreshToken(token string) (ClaimsInterface, error)
}
