package contract_job

// Tópicos/keys sugeridos (o adapter concreto pode usar como padrão).
const (
	TopicStockCommand = "bot.stock.command" // entrada para o worker
	TopicStockResult  = "bot.stock.result"  // saída opcional (se usar 2 fases)
)
