package route

import (
	"github.com/go-chi/chi/v5"
	handler "github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/handlers/users"
)

func InitializeUserRoutes(handle *handler.UserHandler, r chi.Router) {

	r.Route("/users", func(r chi.Router) {
		r.Post("/save", handle.CreateUser)
		r.Get("/", handle.FindByUserName)
	})

}
