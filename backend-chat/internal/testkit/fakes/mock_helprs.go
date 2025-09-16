package mocks

import (
	"crypto/sha256"
	"encoding/hex"

	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
)

func MustUser(u entity_user.User, err error) entity_user.User {
	if err != nil {
		panic(err)
	}
	u.SetID(u.ID())
	return u
}

func Sha256hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func CountByUserName(repo *FakeUserRepo, userName string) int {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	cnt := 0
	for _, u := range repo.Created {
		if u.UserName() == userName {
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
