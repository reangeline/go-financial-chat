package di

import (
	"database/sql"

	user_usecase "github.com/reangeline/go-financial-chat/internal/domain/usecase/user"
	user_repository "github.com/reangeline/go-financial-chat/internal/infra/database/postgres/repository"
	"github.com/reangeline/go-financial-chat/internal/infra/http/handler"
	hasher_bcrypt "github.com/reangeline/go-financial-chat/internal/infra/provider/security"
	"golang.org/x/crypto/bcrypt"
)

func InitializeCreateUser(db *sql.DB) (*handler.UserHandler, error) {

	userRepo := user_repository.NewUserRepository(db)
	hasherBcrypt := hasher_bcrypt.NewBcryptHasher(bcrypt.DefaultCost)
	userUsecase := user_usecase.NewCreateUserUseCase(userRepo, hasherBcrypt)
	findUserByUserNameUsecase := user_usecase.NewFindUserByUserNameUseCase(userRepo)

	user := handler.NewUserHandler(userUsecase, findUserByUserNameUsecase)

	return user, nil

}
