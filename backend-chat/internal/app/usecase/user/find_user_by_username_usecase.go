package user_usecase

import (
	"errors"

	contract_repository "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/user"
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
)

var (
	ErrUserNameAlreadyInUse = errors.New("username already in use")
)

type FindUserByUserNameUseCase struct {
	userRepository contract_repository.UserRepositoryInterface
}

func NewFindUserByUserNameUseCase(userRepository contract_repository.UserRepositoryInterface) *FindUserByUserNameUseCase {
	return &FindUserByUserNameUseCase{
		userRepository: userRepository,
	}
}

func (uc *FindUserByUserNameUseCase) Execute(email string) (entity_user.User, error) {

	user, err := uc.userRepository.FindByUserName(email)

	if err != nil {
		return entity_user.User{}, err
	}

	return user, nil
}
