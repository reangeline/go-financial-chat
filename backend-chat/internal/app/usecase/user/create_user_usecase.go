package user_usecase

import (
	contract_auth "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/auth"
	contract_repository "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/user"
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
)

type CreateUserUseCase struct {
	userRepository contract_repository.UserRepositoryInterface
	hasher         contract_auth.PasswordHasher
}

func NewCreateUserUseCase(
	userRepository contract_repository.UserRepositoryInterface,
	hasher contract_auth.PasswordHasher,
) *CreateUserUseCase {
	return &CreateUserUseCase{
		userRepository: userRepository,
		hasher:         hasher,
	}
}

func (uc *CreateUserUseCase) Execute(username, passaword string) (entity_user.User, error) {

	passHash, err := uc.hasher.Hash(passaword)
	if err != nil {
		return entity_user.User{}, err
	}

	user, err := entity_user.NewUser(username, passHash)
	if err != nil {
		return entity_user.User{}, err
	}

	if isExist, _ := uc.userRepository.FindByUserName(user.UserName()); isExist.ID() != "" {
		return entity_user.User{}, ErrUserNameAlreadyInUse
	}

	if err := uc.userRepository.Save(user); err != nil {
		return entity_user.User{}, err
	}

	return user, nil

}
