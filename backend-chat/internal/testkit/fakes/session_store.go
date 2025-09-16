package mocks

import (
	"sync"

	contract_auth "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/auth"
)

type FakeSessionStore struct {
	mu        sync.RWMutex
	Data      map[string]contract_auth.Session
	CreateErr error
	GetErr    error
	UpdateErr error
	RevokeErr error
}

var _ contract_auth.SessionStore = (*FakeSessionStore)(nil)

func NewFakeSessionStore() *FakeSessionStore {
	return &FakeSessionStore{Data: make(map[string]contract_auth.Session)}
}

func (s *FakeSessionStore) Create(sess contract_auth.Session) error {
	if s.CreateErr != nil {
		return s.CreateErr
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Data[sess.ID] = sess
	return nil
}
func (s *FakeSessionStore) Get(id string) (contract_auth.Session, error) {
	if s.GetErr != nil {
		return contract_auth.Session{}, s.GetErr
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.Data[id]
	if !ok {
		return contract_auth.Session{}, nil
	}
	return v, nil
}
func (s *FakeSessionStore) Update(sess contract_auth.Session) error {
	if s.UpdateErr != nil {
		return s.UpdateErr
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Data[sess.ID] = sess
	return nil
}
func (s *FakeSessionStore) Revoke(id string) error {
	if s.RevokeErr != nil {
		return s.RevokeErr
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Data, id)
	return nil
}
