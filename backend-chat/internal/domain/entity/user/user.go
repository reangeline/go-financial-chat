package entity

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	pkg_entity "github.com/reangeline/go-financial-chat/backend-chat/pkg/entity"
)

var (
	ErrInvalidID       = errors.New("invalid id")
	ErrInvalidName     = errors.New("invalid name")
	ErrInvalidPassHash = errors.New("invalid password hash")
	ErrCreatedAtZero   = errors.New("created_at is nil")
)

type User struct {
	id        string
	username  string
	passHash  string
	createdAt *time.Time
}

func (u *User) SetCreatedAt(time time.Time) {
	u.createdAt = &time
}

func (u *User) SetID(id string) error {
	if strings.TrimSpace(id) == "" {
		return ErrInvalidID
	}
	u.id = id
	return nil
}

func (u User) ID() string            { return u.id }
func (u User) UserName() string      { return u.username }
func (u User) PassHash() string      { return u.passHash }
func (u User) CreatedAt() *time.Time { return u.createdAt }

func NewUser(username, passHash string) (User, error) {

	if err := validateUserName(username); err != nil {
		return User{}, err
	}

	if err := validatePassHash(passHash); err != nil {
		return User{}, err
	}

	return User{
		id:        pkg_entity.NewID().String(),
		username:  username,
		passHash:  passHash,
		createdAt: nil,
	}, nil
}

func validateUserName(name string) error {
	n := strings.TrimSpace(name)

	if n == "" || utf8.RuneCountInString(n) < 2 {
		return ErrInvalidName
	}
	return nil
}

func validatePassHash(h string) error {
	if strings.TrimSpace(h) == "" {
		return ErrInvalidPassHash
	}

	return nil
}
