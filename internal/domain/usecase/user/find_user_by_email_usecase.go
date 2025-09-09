package user_usecase

import (
	"errors"

	contract_repository "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/user"
	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
)

var (
	ErrEmailAlreadyInUse = errors.New("email already in use")
)

type FindUserByEmailUseCase struct {
	userRepository contract_repository.UserRepositoryInterface
}

func NewFindUserByEmailUseCase(userRepository contract_repository.UserRepositoryInterface) *FindUserByEmailUseCase {
	return &FindUserByEmailUseCase{
		userRepository: userRepository,
	}
}

func (uc *FindUserByEmailUseCase) Execute(email string) (entity_user.User, error) {

	validEmail, err := entity_user.ValidEmail(email)
	if err != nil {
		return entity_user.User{}, err
	}

	user, err := uc.userRepository.FindByEmail(validEmail)
	if err != nil {
		return entity_user.User{}, err
	}

	return user, nil
}
