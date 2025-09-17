package contract_repository

import (
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
)

type UserRepositoryInterface interface {
	Save(entity_user.User) error
	FindByUserName(userName string) (entity_user.User, error)
	FindById(id string) (entity_user.User, error)
}
