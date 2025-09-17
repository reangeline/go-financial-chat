package mocks

import (
	"sync"
	"time"

	contract_repository_interface "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/message"
	entity_message "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/message"
)

type FakeMessageRepo struct {
	mu      sync.RWMutex
	Created []entity_message.Message
	SaveErr error
	FindErr error
}

var _ contract_repository_interface.MessageRepositoryInterface = (*FakeMessageRepo)(nil)

// Save persiste a mensagem em memória.
// Define createdAt com base fixa + offset para garantir ordem determinística.
func (r *FakeMessageRepo) Save(m entity_message.Message) error {
	if r.SaveErr != nil {
		return r.SaveErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	base := time.Unix(1_700_000_000, 0).UTC()
	offset := time.Duration(len(r.Created)+1) * time.Second
	m.SetCreatedAt(base.Add(offset))

	r.Created = append(r.Created, m)
	return nil
}

// FindLastByRoom retorna as últimas N mensagens de uma sala.
// Ordenação DESC por createdAt (simulada pela ordem de inserção com offset).
func (r *FakeMessageRepo) FindLastByRoom(roomID string, limit int) ([]entity_message.Message, error) {
	if r.FindErr != nil {
		return nil, r.FindErr
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Filtra por roomID mantendo ordem de inserção
	var filtered []entity_message.Message
	for _, m := range r.Created {
		if m.RoomID() == roomID {
			filtered = append(filtered, m)
		}
	}

	// Coleta do mais recente para o mais antigo (DESC)
	if limit <= 0 || limit > len(filtered) {
		limit = len(filtered)
	}
	out := make([]entity_message.Message, 0, limit)
	for i := len(filtered) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, filtered[i])
	}
	return out, nil
}

// Seed popula o repositório fake com mensagens iniciais.
func (r *FakeMessageRepo) Seed(msgs ...entity_message.Message) {
	r.mu.Lock()
	defer r.mu.Unlock()
	// aplica createdAt determinístico também nos seeded
	base := time.Unix(1_700_000_000, 0).UTC()
	for _, m := range msgs {
		offset := time.Duration(len(r.Created)+1) * time.Second
		m.SetCreatedAt(base.Add(offset))
		r.Created = append(r.Created, m)
	}
}
