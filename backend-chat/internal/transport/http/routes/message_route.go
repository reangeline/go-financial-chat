package route

import (
	"github.com/go-chi/chi/v5"
	handler "github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/handlers/messages"
	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/middleware"
)

func InitializeMessageRoutes(handle *handler.MessageHandler, r chi.Router, secretJwt string) {

	r.Route("/messages", func(r chi.Router) {
		r.With(middleware.AuthJWT([]byte(secretJwt))).Post("/send", handle.SendMessage)
		r.With(middleware.AuthJWT([]byte(secretJwt))).Get("/last", handle.ListLastMessages)
	})
}
