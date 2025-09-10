package mocks

import (
	"sync"

	contract_repository_interface "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/user"
	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"
)

type FakeUserRepo struct {
	mu        sync.RWMutex
	Created   []entity_user.User
	CreateErr error
	FindErr   error
}

var _ contract_repository_interface.UserRepositoryInterface = (*FakeUserRepo)(nil)

func (r *FakeUserRepo) Save(u entity_user.User) error {
	if r.CreateErr != nil {
		return r.CreateErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	r.Created = append(r.Created, u)
	return nil
}

func (r *FakeUserRepo) FindByEmail(email entity_user.Email) (entity_user.User, error) {
	if r.FindErr != nil {
		return entity_user.User{}, r.FindErr
	}

	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, u := range r.Created {
		if u.Email().String() == email.String() {
			return u, nil
		}
	}
	return entity_user.User{}, nil
}

func (r *FakeUserRepo) Seed(users ...entity_user.User) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Created = append(r.Created, users...)
}
