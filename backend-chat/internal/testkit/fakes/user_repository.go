package mocks

import (
	"sync"
	"time"

	contract_repository_interface "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/user"
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/user"
	repository "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/repository/postgres"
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
	baseTime := time.Unix(1_700_000_000, 0).UTC()

	u.SetCreatedAt(baseTime)

	r.Created = append(r.Created, u)
	return nil
}

func (r *FakeUserRepo) FindByUserName(userName string) (entity_user.User, error) {
	if r.FindErr != nil {
		return entity_user.User{}, r.FindErr
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, u := range r.Created {
		if u.UserName() == userName {
			return u, nil
		}
	}

	return entity_user.User{}, repository.ErrUserNotFound
}

func (r *FakeUserRepo) FindById(id string) (entity_user.User, error) {
	if r.FindErr != nil {
		return entity_user.User{}, r.FindErr
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, u := range r.Created {
		if u.ID() == id {
			return u, nil
		}
	}

	return entity_user.User{}, repository.ErrUserNotFound
}

func (r *FakeUserRepo) Seed(users ...entity_user.User) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Created = append(r.Created, users...)
}
