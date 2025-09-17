package contract

import (
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
)

type CreateUserUseCase interface {
	Execute(username, passaword string) (entity_user.User, error)
}
