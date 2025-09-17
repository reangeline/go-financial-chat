package contract_events

// StockResultEvent é publicado pelo backend-bot e consumido pelo backend-chat.
type StockResultEvent struct {
	RoomID        string `json:"room_id"`
	BotUserID     string `json:"author_id"`
	Text          string `json:"text"`
	CorrelationID string `json:"correlation_id"` // original message id
	Ticker        string `json:"ticker"`
	GeneratedAt   string `json:"generated_at"`
}
