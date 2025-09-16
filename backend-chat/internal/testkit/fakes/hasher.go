package mocks

import (
	"errors"

	contract_auth_interface "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/auth"
)

type FakeUserHasher struct {
	HashErr error
	CmpErr  error
}

var _ contract_auth_interface.PasswordHasher = (*FakeUserHasher)(nil)

func (f *FakeUserHasher) Hash(pass string) (string, error) {
	if f.HashErr != nil {
		return "", f.HashErr
	}
	return "HASH(" + pass + ")", nil
}

func (f *FakeUserHasher) Compare(plain, hash string) error {

	if f.CmpErr != nil {
		return f.CmpErr
	}
	if hash == "HASH("+plain+")" {
		return nil
	}
	return errors.New("invalid credentials")
}
