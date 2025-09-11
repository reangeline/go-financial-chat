package entity

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrInvalidID       = errors.New("invalid id")
	ErrInvalidName     = errors.New("invalid name")
	ErrInvalidPassHash = errors.New("invalid password hash")
	ErrCreatedAtZero   = errors.New("created_at is zero")
)

type User struct {
	idUser    string
	username  string
	passHash  string
	createdAt time.Time
}

func (u User) IDUser() string       { return u.idUser }
func (u User) UserName() string     { return u.username }
func (u User) PassHash() string     { return u.passHash }
func (u User) CreatedAt() time.Time { return u.createdAt }

func NewUser(username, passHash string) (User, error) {

	if err := validateUserName(username); err != nil {
		return User{}, err
	}

	if err := validatePassHash(passHash); err != nil {
		return User{}, err
	}

	return User{
		username: username,
		passHash: passHash,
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
