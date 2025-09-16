package di

import (
	"database/sql"

	auth_service "github.com/reangeline/go-financial-chat/backend-chat/internal/app/service/auth"
	hasher_bcrypt "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/auth/bcrypt"
	user_repository "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/repository/postgres"
	session_store "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/session/redis"
	handler "github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/handlers/auth"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

func InitializeAuth(db *sql.DB, rdb *redis.Client, secretJwt string) (*handler.AuthHandlers, error) {

	userRepo := user_repository.NewUserRepository(db)
	hasherBcrypt := hasher_bcrypt.NewBcryptHasher(bcrypt.DefaultCost)
	tokenManager := auth_service.NewTokenManager(secretJwt)

	sessionStore := session_store.NewRedisSessionStore(rdb) // Passe a instância do Redis aqui

	authService := auth_service.NewAuthenticateService(userRepo, hasherBcrypt, tokenManager, sessionStore)

	auth := handler.NewAuthHandlers(authService)

	return auth, nil

}
