package contract_quote

import (
	"errors"
	"time"
)

type Quote struct {
	Ticker    string    // ex.: "AAPL.US"
	Price     float64   // último preço/close
	Currency  string    // ex.: "USD"
	Timestamp time.Time // quando a cotação foi obtida (origem)
}

// Erros sentinela sugeridos (implementação pode exportar)
var (
	ErrNotFound  = errors.New("quote not found")
	ErrTransient = errors.New("transient error fetching quote")
)

// QuoteProvider busca cotação para um ticker normalizado (ex.: "AAPL.US").
type Provider interface {
	GetQuote(ticker string) (Quote, error)
}
