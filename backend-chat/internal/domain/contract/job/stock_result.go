package contract_job

import "time"

// StockResultJob é o payload que o worker gera depois
// de buscar a cotação e que vira uma nova mensagem do bot no chat.
type StockResultJob struct {
	// Correlaciona com o job de origem.
	JobID string `json:"job_id"`

	// ID da sala onde deve ser publicada a resposta.
	RoomID string `json:"room_id"`

	// Conteúdo textual que o bot vai postar.
	Response string `json:"response"`

	// Quem é o "autor" (fixo: bot).
	BotUserID string `json:"bot_user_id"`

	// Quando a resposta foi gerada.
	GeneratedAt time.Time `json:"generated_at"`
}
