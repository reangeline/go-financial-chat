package dto

import "time"

// Representação de mensagem para retorno ao transporte (HTTP/WS).
type MessageView struct {
	ID          string
	ChatID      string
	SenderID    string
	SenderIsBot bool
	Content     string
	CreatedAt   time.Time
}

type ListHistoryInput struct {
	UserID string
	ChatID string
	Limit  int    // máximo 50
	Before string // cursor (messageID ou timestamp) opcional
}

type ListHistoryOutput struct {
	Messages   []MessageView // ASC por CreatedAt
	HasMore    bool
	NextCursor string
}
