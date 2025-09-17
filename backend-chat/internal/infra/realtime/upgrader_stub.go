// internal/infra/realtime/upgrader_stub.go
package realtime

import (
	"fmt"
	"net/http"

	contract "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/realtime"
)

// ConnStub é uma conexão fake que apenas loga as operações.
type ConnStub struct{}

func (c *ConnStub) Write(data []byte) error {
	fmt.Printf("[ConnStub] Write: %s\n", string(data))
	return nil
}

func (c *ConnStub) Close() error {
	fmt.Println("[ConnStub] Close")
	return nil
}

// UpgraderStub é uma implementação fake de Upgrader.
// Sempre retorna uma ConnStub sem realmente fazer upgrade para WebSocket.
type UpgraderStub struct{}

func NewUpgraderStub() *UpgraderStub {
	return &UpgraderStub{}
}

func (u *UpgraderStub) Upgrade(w http.ResponseWriter, r *http.Request) (contract.Conn, error) {
	fmt.Println("[UpgraderStub] Upgrade chamado")
	// Não faz handshake real, apenas retorna uma conexão fake
	return &ConnStub{}, nil
}
