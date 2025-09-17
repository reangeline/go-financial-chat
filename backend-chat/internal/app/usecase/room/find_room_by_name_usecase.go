package room

import (
	"errors"

	contract_repository "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/room"
	entity_room "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/room"
)

var (
	ErrRoomNameAlreadyInUse = errors.New("room name already in use")
)

type FindRoomByRoomNameUseCase struct {
	RoomRepository contract_repository.RoomRepositoryInterface
}

func NewFindRoomByRoomNameUseCase(RoomRepository contract_repository.RoomRepositoryInterface) *FindRoomByRoomNameUseCase {
	return &FindRoomByRoomNameUseCase{
		RoomRepository: RoomRepository,
	}
}

func (uc *FindRoomByRoomNameUseCase) Execute(name string) (entity_room.Room, error) {

	room, err := uc.RoomRepository.FindByName(name)

	if err != nil {
		return entity_room.Room{}, err
	}

	return room, nil
}
