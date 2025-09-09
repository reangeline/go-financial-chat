package contract_repository

import (
	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
)

type UserRepositoryInterface interface {
	Save(entity_user.User) error
	FindByEmail(email entity_user.Email) (entity_user.User, error)
}
