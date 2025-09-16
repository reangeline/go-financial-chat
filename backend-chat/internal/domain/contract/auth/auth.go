package contract_auth

import (
	"errors"
	"time"

	dto "github.com/reangeline/go-financial-chat/backend-chat/internal/app/dto"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type AuthenticateService interface {
	Login(username, plainPassword, userAgent, ip string, now time.Time) (dto.LoginOutputDTO, error)
}
