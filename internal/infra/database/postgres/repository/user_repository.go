package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
)

type UserRepository struct {
	dbConn *sql.DB
}

func NewUserRepository(dbConn *sql.DB) *UserRepository {
	return &UserRepository{
		dbConn: dbConn,
	}
}

func (r *UserRepository) Save(user entity_user.User) error {
	query := `INSERT INTO users (id_user, user_name, pass_hash, created_at) VALUES ($1, $2, $3, $4)`
	_, err := r.dbConn.Exec(query, user.IDUser(), user.UserName(), user.PassHash(), user.CreatedAt())

	if err != nil {
		return fmt.Errorf("failed to insert order: %w", err)
	}

	return nil

}

func (r *UserRepository) FindByUserName(userName string) (entity_user.User, error) {
	query := `SELECT id_user, user_name, pass_hash, created_at FROM users WHERE name_user = $1`

	row := r.dbConn.QueryRow(query, userName)

	var user entity_user.User
	var (
		idUser, username, passHash string
		createdAt                  time.Time
	)

	if err := row.Scan(&idUser, &username, &passHash, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity_user.User{}, fmt.Errorf("user not found: %w", err)
		}
		return entity_user.User{}, err
	}

	return user, nil
}
