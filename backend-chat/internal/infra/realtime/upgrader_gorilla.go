package realtime

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	contract "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/realtime"
)

// ---------- Conn (adapter) ----------

type gorillaConn struct{ c *websocket.Conn }

func (g *gorillaConn) Write(data []byte) error {
	_ = g.c.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return g.c.WriteMessage(websocket.TextMessage, data)
}
func (g *gorillaConn) Close() error {
	_ = g.c.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
		time.Now().Add(2*time.Second),
	)
	return g.c.Close()
}

// ---------- Upgrader (adapter) ----------

type GorillaUpgrader struct {
	upgrader websocket.Upgrader
}

// allowedOrigins: lista de origins aceitos (ex.: "http://localhost:5173").
// Se vazio, permite todos (útil em desenvolvimento).
func NewGorillaUpgrader(allowedOrigins []string) *GorillaUpgrader {
	u := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")

			// Sem Origin (ex.: Insomnia) → permitir
			if strings.TrimSpace(origin) == "" {
				return true
			}

			// Sem lista → permitir tudo (dev)
			if len(allowedOrigins) == 0 {
				return true
			}

			// Correspondência exata
			if slices.Contains(allowedOrigins, origin) {
				return true
			}

			// (Opcional) prefixo para subdomínios em dev, ex.: http://localhost:
			if strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "https://localhost:") {
				// Se quiser liberar qualquer porta do localhost
				return true
			}

			return false
		},
	}
	return &GorillaUpgrader{upgrader: u}
}

func (g *GorillaUpgrader) Upgrade(w http.ResponseWriter, r *http.Request) (contract.Conn, error) {
	conn, err := g.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return nil, err
	}
	return &gorillaConn{c: conn}, nil
}
