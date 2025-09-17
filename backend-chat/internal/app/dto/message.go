package dto

type SendMessageInputDTO struct {
	Text string `json:"text"`
}

type SendMessageOutputDTO struct {
	ID       string `json:"id"`
	AuthorID string `json:"author_id"`
	RoomID   string `json:"room_id"`
	Text     string `json:"text"`
	Username string `json:"username"`
}

// Entrada para o UC (você pode usar RoomID fixo "general" no handler, mas deixo explícito aqui).
type ListLastMessagesInputDTO struct {
	RoomID string `json:"room_id"`
	Limit  int    `json:"limit"` // normalmente 50; se 0, o UC pode defaultar para 50
}

// Saída do UC com a coleção de mensagens.
type ListLastMessagesOutputDTO struct {
	Messages []MessageItemDTO `json:"messages"`
}

// Item de mensagem na listagem.
// AuthorID pode ser nulo (ex.: mensagens do bot); por isso *string com omitempty.
type MessageItemDTO struct {
	ID       string  `json:"id"`
	AuthorID *string `json:"author_id,omitempty"`
	RoomID   string  `json:"room_id"`
	Text     string  `json:"text"`
	Username string  `json:"username"`
}
