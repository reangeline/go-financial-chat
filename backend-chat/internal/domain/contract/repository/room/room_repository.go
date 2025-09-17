package contract_repository

import (
	entity_room "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/room"
)

var ErrRoomNotFound = errRoomNotFound("room not found")

type errRoomNotFound string

func (e errRoomNotFound) Error() string { return string(e) }

type RoomRepositoryInterface interface {
	Save(entity_room.Room) error
	FindByName(name string) (entity_room.Room, error)
	FindByID(id string) (entity_room.Room, error)
}
