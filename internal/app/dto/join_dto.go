package dto

// Entrada/saída do caso de uso "entrar no chat".
type JoinInput struct {
	UserID string
	ChatID string
	Limit  int    // se 0, usar default (ex.: 50); max 50
	Before string // cursor opcional (ex.: messageID) para paginação
}

type JoinOutput struct {
	ChatID     string
	History    []MessageView // ordenado ASC por CreatedAt
	NextCursor string        // opcional (para paginação)
}
