package contract

import (
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
)

type FindAllUserUseCase interface {
	Execute() ([]entity_user.User, error)
}
