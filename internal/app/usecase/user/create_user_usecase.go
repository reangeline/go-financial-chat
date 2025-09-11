package user_usecase

import (
	contract_repository "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/user"
	contract_security "github.com/reangeline/go-financial-chat/internal/domain/contract/security"
	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
)

type CreateUserUseCase struct {
	userRepository contract_repository.UserRepositoryInterface
	hasher         contract_security.PasswordHasher
}

func NewCreateUserUseCase(
	userRepository contract_repository.UserRepositoryInterface,
	hasher contract_security.PasswordHasher,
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

	if isExist, _ := uc.userRepository.FindByUserName(user.UserName()); isExist.IDUser() != "" {
		return entity_user.User{}, ErrUserNameAlreadyInUse
	}

	if err := uc.userRepository.Save(user); err != nil {
		return entity_user.User{}, err
	}

	return user, nil

}
