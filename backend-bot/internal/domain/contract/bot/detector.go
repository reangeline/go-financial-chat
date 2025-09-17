package contract_bot

type CommandDetector interface {
	DetectStockCommand(text string) (string, bool)
}
