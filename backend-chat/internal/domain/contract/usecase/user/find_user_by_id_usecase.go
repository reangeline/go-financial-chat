package contract

import (
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
)

type FindUserByIdNameUseCase interface {
	Execute(id string) (entity_user.User, error)
}
