package contract_bot

// CommandDetector identifica comandos de bot em um texto.
// Mantemos específico ao desafio: hoje apenas /stock=...
type CommandDetector interface {
	// DetectStockCommand retorna (ticker normalizado, true) se o texto for um comando válido,
	// ou ("", false) caso contrário.
	DetectStockCommand(text string) (string, bool)
}
