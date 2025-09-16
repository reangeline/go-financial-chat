package realtime

import (
	"fmt"

	contract "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/realtime"
)

// HubStub é uma implementação fake só para testes de integração.
// Não mantém conexões nem faz broadcast real.
type HubStub struct{}

func NewHubStub() *HubStub {
	return &HubStub{}
}

func (h *HubStub) Join(roomID, userID string, conn contract.Conn) error {
	fmt.Printf("[HubStub] Join: user=%s room=%s\n", userID, roomID)
	// não armazena a conexão, apenas loga
	return nil
}

func (h *HubStub) Leave(roomID, userID string) {
	fmt.Printf("[HubStub] Leave: user=%s room=%s\n", userID, roomID)
}

func (h *HubStub) Publish(roomID string, payload []byte) error {
	fmt.Printf("[HubStub] Publish: room=%s payload=%s\n", roomID, string(payload))
	return nil
}
