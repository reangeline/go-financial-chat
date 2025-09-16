package user_usecase

import (
	"errors"

	contract_auth "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/auth"
	contract_repository "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/user"
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type LoginUserUseCase struct {
	userRepository contract_repository.UserRepositoryInterface
	hasher         contract_auth.PasswordHasher
}

func NewLoginUserUseCase(
	userRepository contract_repository.UserRepositoryInterface,
	hasher contract_auth.PasswordHasher,
) *LoginUserUseCase {
	return &LoginUserUseCase{
		userRepository: userRepository,
		hasher:         hasher,
	}
}

func (uc *LoginUserUseCase) Execute(username, plainPassword string) (entity_user.User, error) {

	u, err := uc.userRepository.FindByUserName(username)
	if err != nil {
		return entity_user.User{}, err
	}

	if u.ID() == "" {
		return entity_user.User{}, ErrInvalidCredentials
	}

	if err := uc.hasher.Compare(plainPassword, u.PassHash()); err != nil {
		return entity_user.User{}, ErrInvalidCredentials
	}

	return u, nil
}
