// internal/infra/realtime/upgrader_gorilla.go
package realtime

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	contract "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/realtime"
)

// ---------- Conn (adapter) ----------

type gorillaConn struct {
	c *websocket.Conn
}

func (g *gorillaConn) Write(data []byte) error {
	// Deadline evita travar em clientes lentos
	_ = g.c.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return g.c.WriteMessage(websocket.TextMessage, data)
}

func (g *gorillaConn) Close() error {
	// Envia close frame e fecha
	_ = g.c.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(2*time.Second))
	return g.c.Close()
}

// ---------- Upgrader (adapter) ----------

type GorillaUpgrader struct {
	upgrader websocket.Upgrader
}

// allowedOrigins: lista de origins aceitos (ex.: http://localhost:3000).
// Se vazio, permite todos (útil apenas para desenvolvimento).
func NewGorillaUpgrader(allowedOrigins []string) *GorillaUpgrader {
	u := websocket.Upgrader{
		// Tamanhos padrão — ajuste se precisar
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,

		// Validação de origem (CORS do WS)
		// CheckOrigin: func(r *http.Request) bool {
		// 	if len(allowedOrigins) == 0 {
		// 		return true
		// 	}
		// 	origin := r.Header.Get("Origin")
		// 	return slices.Contains(allowedOrigins, origin)
		// },
	}
	return &GorillaUpgrader{upgrader: u}
}

func (g *GorillaUpgrader) Upgrade(w http.ResponseWriter, r *http.Request) (contract.Conn, error) {
	// Handshake HTTP → WS
	conn, err := g.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return nil, err
	}

	// Opcionalmente: configure limites/heartbeats aqui (read limit, pong handler etc.)
	// conn.SetReadLimit(1 << 20) // 1MB por mensagem
	// conn.SetPongHandler(func(string) error {
	// 	_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	// 	return nil
	// })

	return &gorillaConn{c: conn}, nil
}
