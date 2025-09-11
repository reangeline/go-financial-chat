package route

import (
	"github.com/go-chi/chi/v5"
	"github.com/reangeline/go-financial-chat/internal/infra/http/handler"
)

func InitializeUserRoutes(handle *handler.UserHandler, r chi.Router) {

	r.Route("/user", func(r chi.Router) {
		r.Post("/save", handle.CreateUser)
	})

}
