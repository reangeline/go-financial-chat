package di

import (
	"database/sql"

	room_usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/room"
	room_repository "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/repository/postgres"
	handler "github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/handlers/room"
)

func InitializeRoom(db *sql.DB) (*handler.RoomHandler, error) {

	roomRepo := room_repository.NewRoomRepository(db)
	roomUsecase := room_usecase.NewFindRoomByRoomNameUseCase(roomRepo)

	user := handler.NewRoomHandler(roomUsecase)

	return user, nil

}
