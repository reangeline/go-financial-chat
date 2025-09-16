package contract

import (
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
)

type FindUserByUserNameUseCase interface {
	Execute(username string) (entity_user.User, error)
}
