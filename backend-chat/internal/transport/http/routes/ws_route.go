package route

import (
	"github.com/go-chi/chi/v5"
	ws "github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/handlers/ws"
)

func InitializeWSRoutes(handle *ws.WSHandler, r chi.Router) {
	r.Get("/ws", handle.Upgrade)
}
