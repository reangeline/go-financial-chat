package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	entity_room "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/room"
)

var (
	ErrRoomNotFound = errors.New("room not found")
)

type RoomRepository struct {
	dbConn *sql.DB
}

func NewRoomRepository(dbConn *sql.DB) *RoomRepository {
	return &RoomRepository{dbConn: dbConn}
}

// Save insere uma nova room (id, name). created_at fica a cargo do banco (DEFAULT NOW()).
func (r *RoomRepository) Save(room entity_room.Room) error {
	const query = `INSERT INTO rooms (id, name) VALUES ($1, $2)`
	if _, err := r.dbConn.Exec(query, room.ID(), room.Name()); err != nil {
		return fmt.Errorf("failed to insert room: %w", err)
	}
	return nil
}

// FindByName busca a room pelo nome e reconstrói a entidade.
func (r *RoomRepository) FindByName(name string) (entity_room.Room, error) {
	const query = `SELECT id, name, created_at FROM rooms WHERE name = $1`
	row := r.dbConn.QueryRow(query, name)

	var (
		id        string
		rmName    string
		createdAt time.Time
	)
	if err := row.Scan(&id, &rmName, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity_room.Room{}, ErrRoomNotFound
		}
		return entity_room.Room{}, err
	}

	rm, err := entity_room.NewRoom(rmName)
	if err != nil {
		return entity_room.Room{}, err
	}
	_ = rm.SetID(id)
	rm.SetCreatedAt(createdAt)

	return rm, nil
}

// FindByID busca a room pelo ID e reconstrói a entidade.
func (r *RoomRepository) FindByID(id string) (entity_room.Room, error) {
	const query = `SELECT id, name, created_at FROM rooms WHERE id = $1`
	row := r.dbConn.QueryRow(query, id)

	var (
		rmID      string
		rmName    string
		createdAt time.Time
	)
	if err := row.Scan(&rmID, &rmName, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity_room.Room{}, ErrRoomNotFound
		}
		return entity_room.Room{}, err
	}

	rm, err := entity_room.NewRoom(rmName)
	if err != nil {
		return entity_room.Room{}, err
	}
	_ = rm.SetID(rmID)
	rm.SetCreatedAt(createdAt)

	return rm, nil
}
