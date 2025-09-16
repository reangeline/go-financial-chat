package contract_job

// StockCommandJob é o payload que o backend-bot consome.
type StockCommandJob struct {
	JobID             string `json:"job_id"`
	RoomID            string `json:"room_id"`
	AuthorID          string `json:"author_id"`
	OriginalMessageID string `json:"original_message_id"`
	Ticker            string `json:"ticker"`
	CreatedAtRFC3339  string `json:"created_at"`
}
