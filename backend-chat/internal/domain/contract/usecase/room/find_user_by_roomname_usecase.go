package contract

import (
	entity_user "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/room"
)

type FindByRoomNameUseCase interface {
	Execute(username string) (entity_user.Room, error)
}
