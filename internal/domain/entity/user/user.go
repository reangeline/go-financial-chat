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
	ErrInvalidEmail    = errors.New("invalid email")
	ErrInvalidPassHash = errors.New("invalid password hash")
	ErrCreatedAtZero   = errors.New("created_at is zero")
)

type User struct {
	idUser    string
	username  string
	email     Email
	passHash  string
	createdAt time.Time
}

func (u User) IDUser() string       { return u.idUser }
func (u User) Name() string         { return u.username }
func (u User) Email() Email         { return u.email }
func (u User) PassHash() string     { return u.passHash }
func (u User) CreatedAt() time.Time { return u.createdAt }

func NewUser(idUser, username, email, passHash string, createdAt time.Time) (User, error) {
	if strings.TrimSpace(idUser) == "" {
		return User{}, ErrInvalidID
	}

	if err := validateUserName(username); err != nil {
		return User{}, err
	}

	validEmail, err := ValidEmail(email)
	if err != nil {
		return User{}, err
	}

	if err := validatePassHash(passHash); err != nil {
		return User{}, err
	}

	if err := validatePassHash(passHash); err != nil {
		return User{}, err
	}
	if createdAt.IsZero() {
		return User{}, ErrCreatedAtZero
	}

	return User{
		idUser:    idUser,
		username:  username,
		email:     validEmail,
		passHash:  passHash,
		createdAt: createdAt.UTC(),
	}, nil
}

type Email struct {
	value string
}

func (e Email) String() string { return e.value }

func NormalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func ValidEmail(raw string) (Email, error) {
	n := NormalizeEmail(raw)

	if n == "" || !strings.Contains(n, "@") || strings.HasPrefix(n, "@") || strings.HasSuffix(n, "@") {
		return Email{}, ErrInvalidEmail
	}
	return Email{value: n}, nil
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

func (u *User) RenameUserName(newUserName string) error {
	if err := validateUserName(newUserName); err != nil {
		return err
	}
	u.username = strings.TrimSpace(newUserName)
	return nil
}
