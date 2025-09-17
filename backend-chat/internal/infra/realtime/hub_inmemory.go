// internal/infra/realtime/hub_inmemory.go
package realtime

import (
	"fmt"
	"sync"

	contract "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/realtime"
)

// InMemoryHub mantém conexões em memória, agrupadas por room.
// rooms[roomID][userID] = Conn
type InMemoryHub struct {
	mu    sync.RWMutex
	rooms map[string]map[string]contract.Conn
}

func NewInMemoryHub() *InMemoryHub {
	return &InMemoryHub{
		rooms: make(map[string]map[string]contract.Conn),
	}
}

func (h *InMemoryHub) Join(roomID, userID string, conn contract.Conn) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.rooms[roomID]; !ok {
		h.rooms[roomID] = make(map[string]contract.Conn)
	}
	// Fecha conexão anterior do mesmo user na mesma sala (se existir)
	if old, ok := h.rooms[roomID][userID]; ok && old != nil {
		_ = old.Close()
	}
	h.rooms[roomID][userID] = conn

	fmt.Printf("[InMemoryHub] Join user=%s room=%s\n", userID, roomID)
	return nil
}

func (h *InMemoryHub) Leave(roomID, userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	conns, ok := h.rooms[roomID]
	if !ok {
		return
	}
	if c, ok := conns[userID]; ok && c != nil {
		_ = c.Close()
	}
	delete(conns, userID)
	if len(conns) == 0 {
		delete(h.rooms, roomID)
	}

	fmt.Printf("[InMemoryHub] Leave user=%s room=%s\n", userID, roomID)
}

func (h *InMemoryHub) Publish(roomID string, payload []byte) error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	conns, ok := h.rooms[roomID]
	if !ok || len(conns) == 0 {
		return nil // sem inscritos, nada a fazer
	}

	for uid, c := range conns {
		if c == nil {
			continue
		}
		if err := c.Write(payload); err != nil {
			// Nesta versão simples só logamos; uma versão mais robusta
			// poderia marcar para remoção assíncrona.
			fmt.Printf("[InMemoryHub] Write error user=%s room=%s err=%v\n", uid, roomID, err)
		}
	}
	return nil
}
