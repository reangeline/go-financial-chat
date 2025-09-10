package mocks

import (
	"crypto/sha256"
	"encoding/hex"

	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
)

func MustUser(u entity_user.User, err error) entity_user.User {
	if err != nil {
		panic(err)
	}
	return u
}

func Sha256hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func CountByEmail(repo *FakeUserRepo, email string) int {
	repo.mu.RLock()
	defer repo.mu.RUnlock()
	norm := entity_user.NormalizeEmail(email)
	cnt := 0
	for _, u := range repo.Created {
		if u.Email().String() == norm {
			cnt++
		}
	}
	return cnt
}

func Last(repo *FakeUserRepo) entity_user.User {
	repo.mu.RLock()
	defer repo.mu.RUnlock()
	return repo.Created[len(repo.Created)-1]
}
