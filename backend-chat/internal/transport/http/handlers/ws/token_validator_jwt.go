// internal/transport/http/handlers/ws/token_validator_jwt.go
package ws

import (
	"errors"
	"strings"

	provider_auth "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/auth/jwt" // ajuste o import se seu path for diferente
)

type jwtAccessValidator struct {
	mgr *provider_auth.JWTManager
}

func NewJWTAccessValidator(mgr *provider_auth.JWTManager) *jwtAccessValidator {
	return &jwtAccessValidator{mgr: mgr}
}

// ValidateAccess valida o access token e retorna o userID (sub).
func (v *jwtAccessValidator) ValidateAccess(token string) (string, error) {
	claims, err := v.mgr.VerifyAccessToken(strings.TrimSpace(token))
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(claims.Subject) == "" {
		return "", errors.New("empty subject")
	}
	return claims.Subject, nil
}
