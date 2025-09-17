package user_usecase

import (
	contract_repository "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/user"
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
)

type FindUserByIdUseCase struct {
	userRepository contract_repository.UserRepositoryInterface
}

func NewFindUserByIdUseCase(userRepository contract_repository.UserRepositoryInterface) *FindUserByIdUseCase {
	return &FindUserByIdUseCase{
		userRepository: userRepository,
	}
}

func (uc *FindUserByIdUseCase) Execute(id string) (entity_user.User, error) {

	user, err := uc.userRepository.FindById(id)

	if err != nil {
		return entity_user.User{}, err
	}

	return user, nil
}
