package user_usecase

import (
	"time"

	contract_repository "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/user"
	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
)

type CreateUserUseCase struct {
	userRepository contract_repository.UserRepositoryInterface
}

func NewCreateUserUseCase(userRepository contract_repository.UserRepositoryInterface) *CreateUserUseCase {
	return &CreateUserUseCase{
		userRepository: userRepository,
	}
}

func (uc *CreateUserUseCase) Execute(idUser, username, email, passHash string, createdAt time.Time) (entity_user.User, error) {

	user, err := entity_user.NewUser(idUser, username, email, passHash, createdAt)
	if err != nil {
		return entity_user.User{}, err
	}

	if isExist, _ := uc.userRepository.FindByEmail(user.Email()); isExist.IDUser() != "" {
		return entity_user.User{}, ErrEmailAlreadyInUse
	}

	if err := uc.userRepository.Save(user); err != nil {
		return entity_user.User{}, err
	}

	return user, nil

}
