package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
)

var (
	ErrUserNotFound = errors.New("user not found")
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
	query := `INSERT INTO users (id, username, pass_hash) VALUES ($1, $2, $3)`
	_, err := r.dbConn.Exec(query, user.ID(), user.UserName(), user.PassHash())

	if err != nil {
		return fmt.Errorf("failed to insert order: %w", err)
	}

	return nil

}

func (r *UserRepository) FindByUserName(userName string) (entity_user.User, error) {
	query := `SELECT id, username, pass_hash, created_at FROM users WHERE username = $1`

	row := r.dbConn.QueryRow(query, userName)

	var user entity_user.User
	var (
		id, username, passHash string
		createdAt              time.Time
	)

	if err := row.Scan(&id, &username, &passHash, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity_user.User{}, ErrUserNotFound
		}
		return entity_user.User{}, err
	}

	user, err := entity_user.NewUser(username, passHash)
	if err != nil {
		return entity_user.User{}, err
	}

	user.SetID(id)
	user.SetCreatedAt(createdAt)

	return user, nil
}

func (r *UserRepository) FindById(idUser string) (entity_user.User, error) {
	query := `SELECT id, username, pass_hash, created_at FROM users WHERE id = $1`

	row := r.dbConn.QueryRow(query, idUser)

	var user entity_user.User
	var (
		id, username, passHash string
		createdAt              time.Time
	)

	if err := row.Scan(&id, &username, &passHash, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity_user.User{}, ErrUserNotFound
		}
		return entity_user.User{}, err
	}

	user, err := entity_user.NewUser(username, passHash)
	if err != nil {
		return entity_user.User{}, err
	}

	user.SetID(id)
	user.SetCreatedAt(createdAt)

	return user, nil
}
