package mocks

import (
	"sync"
	"time"

	contract_repository_interface "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/room"
	entity_room "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/room"
)

type FakeRoomRepo struct {
	mu      sync.RWMutex
	Created []entity_room.Room
	SaveErr error
	FindErr error
}

var _ contract_repository_interface.RoomRepositoryInterface = (*FakeRoomRepo)(nil)

func (r *FakeRoomRepo) Save(room entity_room.Room) error {
	if r.SaveErr != nil {
		return r.SaveErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	baseTime := time.Unix(1_700_000_000, 0).UTC()
	room.SetCreatedAt(baseTime)

	r.Created = append(r.Created, room)
	return nil
}

func (r *FakeRoomRepo) FindByName(name string) (entity_room.Room, error) {
	if r.FindErr != nil {
		return entity_room.Room{}, r.FindErr
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, rm := range r.Created {
		if rm.Name() == name {
			return rm, nil
		}
	}
	return entity_room.Room{}, contract_repository_interface.ErrRoomNotFound
}

func (r *FakeRoomRepo) FindByID(id string) (entity_room.Room, error) {
	if r.FindErr != nil {
		return entity_room.Room{}, r.FindErr
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, rm := range r.Created {
		if rm.ID() == id {
			return rm, nil
		}
	}
	return entity_room.Room{}, contract_repository_interface.ErrRoomNotFound
}

// Seed adiciona rooms iniciais no repositório fake
func (r *FakeRoomRepo) Seed(rooms ...entity_room.Room) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Created = append(r.Created, rooms...)
}
