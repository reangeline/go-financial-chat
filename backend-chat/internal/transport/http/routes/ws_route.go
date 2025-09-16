package route

import (
	"github.com/go-chi/chi/v5"
	ws "github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/handlers/ws"
	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/middleware"
)

func InitializeWSRoutes(handle *ws.WSHandler, r chi.Router, secretJwt string) {
	r.With(middleware.AuthJWT([]byte(secretJwt))).Get("/ws", handle.Upgrade)
}
