package mocks

import (
	"errors"
	"strings"
	"time"

	contract_auth "github.com/reangeline/go-financial-chat/internal/domain/contract/auth"
)

type FakeTokenManager struct {
	IssueAccessErr   error
	IssueRefreshErr  error
	VerifyAccessErr  error
	VerifyRefreshErr error
	Now              func() time.Time
}

var _ contract_auth.TokenManagerInterface = (*FakeTokenManager)(nil)

func (tm *FakeTokenManager) baseNow() time.Time {
	if tm.Now != nil {
		return tm.Now()
	}
	return time.Now().UTC()
}

func (tm *FakeTokenManager) IssueAccessToken(uid, sid string, ttl time.Duration, _ map[string]any) (string, time.Time, error) {
	if tm.IssueAccessErr != nil {
		return "", time.Time{}, tm.IssueAccessErr
	}
	exp := tm.baseNow().Add(ttl)
	return "access:" + uid + ":" + sid, exp, nil
}
func (tm *FakeTokenManager) VerifyAccessToken(tok string) (contract_auth.ClaimsInterface, error) {
	if tm.VerifyAccessErr != nil {
		return contract_auth.ClaimsInterface{}, tm.VerifyAccessErr
	}
	parts := strings.Split(tok, ":")
	if len(parts) != 3 || parts[0] != "access" {
		return contract_auth.ClaimsInterface{}, errors.New("bad token")
	}
	return contract_auth.ClaimsInterface{
		Subject:   parts[1],
		SessionID: parts[2],
		IssuedAt:  tm.baseNow().Add(-time.Minute),
		ExpiresAt: tm.baseNow().Add(time.Hour),
	}, nil
}
func (tm *FakeTokenManager) IssueRefreshToken(uid, sid string, ttl time.Duration, _ map[string]any) (string, time.Time, error) {
	if tm.IssueRefreshErr != nil {
		return "", time.Time{}, tm.IssueRefreshErr
	}
	exp := tm.baseNow().Add(ttl)
	// adiciona um sufixo para facilitar distinguir após rotação
	return "refresh:" + uid + ":" + sid + ":" + tm.baseNow().Format("150405"), exp, nil
}
func (tm *FakeTokenManager) VerifyRefreshToken(tok string) (contract_auth.ClaimsInterface, error) {
	if tm.VerifyRefreshErr != nil {
		return contract_auth.ClaimsInterface{}, tm.VerifyRefreshErr
	}
	parts := strings.Split(tok, ":")
	if len(parts) < 3 || parts[0] != "refresh" {
		return contract_auth.ClaimsInterface{}, errors.New("bad token")
	}
	return contract_auth.ClaimsInterface{
		Subject:   parts[1],
		SessionID: parts[2],
		IssuedAt:  tm.baseNow().Add(-time.Hour),
		ExpiresAt: tm.baseNow().Add(24 * time.Hour),
	}, nil
}
