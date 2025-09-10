package auth_usecase

import (
	contract_auth "github.com/reangeline/go-financial-chat/internal/domain/contract/auth"
)

type LogoutUseCase struct {
	sessions contract_auth.SessionStoreInterface
}

func NewLogoutUseCase(s contract_auth.SessionStoreInterface) *LogoutUseCase {
	return &LogoutUseCase{sessions: s}
}

func (uc *LogoutUseCase) Execute(sessionID string) error {
	return uc.sessions.Revoke(sessionID)
}
