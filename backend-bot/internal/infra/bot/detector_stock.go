package bot

import (
	"regexp"
	"strings"

	contract_bot "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/bot"
)

var stockCmdRx = regexp.MustCompile(`(?i)^\s*/stock\s*=\s*([a-z0-9._-]+)\s*$`)

// StockCommandDetector implementa a detecção do comando /stock=...
type StockCommandDetector struct{}

func NewStockCommandDetector() contract_bot.CommandDetector {
	return &StockCommandDetector{}
}

func (d *StockCommandDetector) DetectStockCommand(text string) (string, bool) {
	s := strings.TrimSpace(text)
	m := stockCmdRx.FindStringSubmatch(s)
	if len(m) != 2 {
		return "", false
	}
	// normaliza ticker para UPPERCASE
	return strings.ToUpper(m[1]), true
}
