package user_usecase

import (
	"errors"

	contract_repository "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/user"
	contract_security "github.com/reangeline/go-financial-chat/internal/domain/contract/security"
	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type LoginUserUseCase struct {
	userRepository contract_repository.UserRepositoryInterface
	hasher         contract_security.PasswordHasher
}

func NewLoginUserUseCase(
	userRepository contract_repository.UserRepositoryInterface,
	hasher contract_security.PasswordHasher,
) *LoginUserUseCase {
	return &LoginUserUseCase{
		userRepository: userRepository,
		hasher:         hasher,
	}
}

func (uc *LoginUserUseCase) Execute(email, plainPassword string) (entity_user.User, error) {
	validEmail, err := entity_user.ValidEmail(email)
	if err != nil {
		return entity_user.User{}, err
	}

	u, err := uc.userRepository.FindByEmail(validEmail)
	if err != nil {
		return entity_user.User{}, err
	}

	if u.IDUser() == "" {
		return entity_user.User{}, ErrInvalidCredentials
	}

	if err := uc.hasher.Compare(plainPassword, u.PassHash()); err != nil {
		return entity_user.User{}, ErrInvalidCredentials
	}

	return u, nil
}
