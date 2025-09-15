// internal/domain/contract/realtime/upgrader/contract.go
package contract_realtime

import "net/http"

// Upgrader abstrai o upgrade HTTP → WebSocket (ou protocolo similar).
// Isso permite trocar a implementação (gorilla, nhooyr, etc.) sem tocar no handler.
type Upgrader interface {
	// Upgrade deve validar o request (origem, headers, etc.), efetuar o handshake
	// e devolver uma conexão que obedece à interface Conn (definida no pacote realtime).
	Upgrade(w http.ResponseWriter, r *http.Request) (Conn, error)
}
