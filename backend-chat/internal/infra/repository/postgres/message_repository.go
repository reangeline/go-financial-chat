package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	entity_message "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/entity/message"
)

var (
	ErrMessageNotFound = errors.New("message not found")
)

type MessageRepository struct {
	dbConn *sql.DB
}

func NewMessageRepository(dbConn *sql.DB) *MessageRepository {
	return &MessageRepository{
		dbConn: dbConn,
	}
}

// Save insere uma nova mensagem no banco.
// O created_at será responsabilidade do banco (DEFAULT now()).
func (r *MessageRepository) Save(msg entity_message.Message) error {
	query := `INSERT INTO messages (id, author_id, room_id, text) VALUES ($1, $2, $3, $4)`
	_, err := r.dbConn.Exec(query, msg.ID(), msg.AuthorID(), msg.RoomID(), msg.Text())
	if err != nil {
		return fmt.Errorf("failed to insert message: %w", err)
	}
	return nil
}

// FindLastByRoom retorna as últimas N mensagens de uma sala,
// ordenadas por created_at DESC.
func (r *MessageRepository) FindLastByRoom(roomID string, limit int) ([]entity_message.Message, error) {
	query := `SELECT id, author_id, room_id, text, created_at
	          FROM messages
	          WHERE room_id = $1
	          ORDER BY created_at DESC
	          LIMIT $2`

	rows, err := r.dbConn.Query(query, roomID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query messages: %w", err)
	}
	defer rows.Close()

	var messages []entity_message.Message
	for rows.Next() {
		var (
			id, authorID, roomIDRow, text string
			createdAt                     time.Time
		)
		if err := rows.Scan(&id, &authorID, &roomIDRow, &text, &createdAt); err != nil {
			return nil, err
		}

		msg, err := entity_message.NewMessage(authorID, roomIDRow, text)
		if err != nil {
			return nil, err
		}

		// overwrite with values from DB
		msg.SetID(id)
		msg.SetCreatedAt(createdAt)

		messages = append(messages, msg)
	}

	if len(messages) == 0 {
		return nil, ErrMessageNotFound
	}

	return messages, nil
}
