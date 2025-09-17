package auth_usecase

import (
	contract_auth "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/auth"
)

type LogoutUseCase struct {
	sessions contract_auth.SessionStore
}

func NewLogoutUseCase(s contract_auth.SessionStore) *LogoutUseCase {
	return &LogoutUseCase{sessions: s}
}

func (uc *LogoutUseCase) Execute(sessionID string) error {
	return uc.sessions.Revoke(sessionID)
}
