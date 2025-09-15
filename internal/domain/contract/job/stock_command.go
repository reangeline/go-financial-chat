package contract_job

import "time"

// StockCommandJob representa um comando detectado no chat
// que deve ser processado pelo bot (ex.: /stock=aapl.us).
type StockCommandJob struct {
	// Identificador único do job (pode ser o mesmo da mensagem original).
	JobID string `json:"job_id"`

	// ID da sala onde a mensagem foi enviada.
	RoomID string `json:"room_id"`

	// ID do usuário que solicitou.
	AuthorID string `json:"author_id"`

	// ID da mensagem original (para correlacionar e evitar duplicação).
	OriginalMessageID string `json:"original_message_id"`

	// Ticker solicitado, já normalizado (ex.: "AAPL.US").
	Ticker string `json:"ticker"`

	// Quando o job foi criado.
	CreatedAt time.Time `json:"created_at"`
}
