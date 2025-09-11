package contract

import (
	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
)

type FindUserByUserNameUseCaseInterface interface {
	Execute(username string) (entity_user.User, error)
}
