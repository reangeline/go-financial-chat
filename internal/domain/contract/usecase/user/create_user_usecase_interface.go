package contract

import (
	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
)

type CreateUserUseCaseInterface interface {
	Execute(username, passaword string) (entity_user.User, error)
}
