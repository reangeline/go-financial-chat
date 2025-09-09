package user_usecase_test

import (
	"sync"

	contract_repository_interface "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/user"
	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
)

type FakeUserRepo struct {
	mu        sync.RWMutex
	created   []entity_user.User
	createErr error
	findErr   error
}

var _ contract_repository_interface.UserRepositoryInterface = (*FakeUserRepo)(nil)

func (r *FakeUserRepo) Save(u entity_user.User) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	r.created = append(r.created, u)
	return nil
}

func (r *FakeUserRepo) FindByEmail(email entity_user.Email) (entity_user.User, error) {
	if r.findErr != nil {
		return entity_user.User{}, r.findErr
	}

	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, u := range r.created {
		if u.Email().String() == email.String() {
			return u, nil
		}
	}
	return entity_user.User{}, nil
}

func (r *FakeUserRepo) Seed(users ...entity_user.User) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.created = append(r.created, users...)
}
