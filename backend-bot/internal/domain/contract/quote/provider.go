package contract_quote

import (
	"errors"
	"time"
)

type Quote struct {
	Ticker    string
	Price     float64
	Currency  string
	Timestamp time.Time
}

var (
	ErrNotFound  = errors.New("quote not found")
	ErrTransient = errors.New("transient error fetching quote")
)

type Provider interface {
	GetQuote(ticker string) (Quote, error)
}
