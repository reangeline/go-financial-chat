package route

import (
	"github.com/go-chi/chi/v5"
	handler "github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/handlers/auth"
)

func InitializeLoginRoutes(handle *handler.AuthHandlers, r chi.Router) {

	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", handle.Login)
	})

}
