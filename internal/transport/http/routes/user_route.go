package route

import (
	"github.com/go-chi/chi/v5"
	handler "github.com/reangeline/go-financial-chat/internal/transport/http/handlers"
)

func InitializeUserRoutes(handle *handler.UserHandler, r chi.Router) {

	r.Route("/user", func(r chi.Router) {
		r.Post("/save", handle.CreateUser)
	})

}
