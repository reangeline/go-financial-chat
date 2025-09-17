package route

import (
	"github.com/go-chi/chi/v5"
	handler "github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/handlers/room"
	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/middleware"
)

func InitializeRoomRoutes(handle *handler.RoomHandler, r chi.Router, secretJwt string) {

	r.Route("/rooms", func(r chi.Router) {
		r.With(middleware.AuthJWT([]byte(secretJwt))).Get("/", handle.FindByRoomName)
	})

}
