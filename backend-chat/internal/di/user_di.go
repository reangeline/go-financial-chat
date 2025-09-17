package di

import (
	"database/sql"

	user_usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/user"
	hasher_bcrypt "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/auth/bcrypt"
	user_repository "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/repository/postgres"
	handler "github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/handlers/users"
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
