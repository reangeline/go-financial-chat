package stooq

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	contract_quote "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/quote"
)

type Provider struct {
	baseURL string
	client  *http.Client
	// você pode adicionar retries/backoff aqui no futuro
}

func NewProvider(baseURL string, httpClient *http.Client) *Provider {
	if baseURL == "" {
		baseURL = "https://stooq.com/q/l/?f=sd2t2ohlcv&h&e=csv&s="
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 5 * time.Second}
	}
	return &Provider{baseURL: baseURL, client: httpClient}
}

func (p *Provider) GetQuote(ticker string) (contract_quote.Quote, error) {

	t := strings.TrimSpace(ticker)
	if t == "" {
		return contract_quote.Quote{}, contract_quote.ErrNotFound
	}

	url := fmt.Sprintf(`%s?s=%s.us&f=sd2t2ohlcv&h&e=csv`, p.baseURL, strings.ToLower(t))

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return contract_quote.Quote{}, err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return contract_quote.Quote{}, contract_quote.ErrTransient
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return contract_quote.Quote{}, contract_quote.ErrTransient
	}
	if resp.StatusCode != 200 {

		return contract_quote.Quote{}, contract_quote.ErrNotFound
	}

	r := csv.NewReader(resp.Body)
	records, err := r.ReadAll()
	if err != nil || len(records) < 2 {
		return contract_quote.Quote{}, contract_quote.ErrTransient
	}

	fmt.Println(r)
	// Cabeçalho esperado: Symbol,Date,Time,Open,High,Low,Close,Volume
	header := records[0]
	row := records[1]
	if len(header) < 8 || len(row) < 8 {
		return contract_quote.Quote{}, contract_quote.ErrTransient
	}

	// Map simples
	idx := func(name string) int {
		for i, h := range header {
			if strings.EqualFold(strings.TrimSpace(h), name) {
				return i
			}
		}
		return -1
	}
	iSym, iClose, iDate, iTime := idx("Symbol"), idx("Close"), idx("Date"), idx("Time")
	if iSym < 0 || iClose < 0 || iDate < 0 || iTime < 0 {
		return contract_quote.Quote{}, contract_quote.ErrTransient
	}

	sym := strings.TrimSpace(row[iSym])
	closeStr := strings.TrimSpace(row[iClose])
	if closeStr == "N/D" || closeStr == "" || sym == "" {
		return contract_quote.Quote{}, contract_quote.ErrNotFound
	}
	price, err := strconv.ParseFloat(closeStr, 64)
	if err != nil {
		return contract_quote.Quote{}, contract_quote.ErrTransient
	}

	// Timestamp: stooq retorna data/hora no fuso de Warsaw; tratamos como local → UTC básico
	date := strings.TrimSpace(row[iDate]) // yyyy-mm-dd
	tm := strings.TrimSpace(row[iTime])   // hh:mm:ss
	tsStr := fmt.Sprintf("%sT%sZ", date, tm)
	ts, _ := time.Parse(time.RFC3339, tsStr) // se falhar, usa now
	if ts.IsZero() {
		ts = time.Now().UTC()
	}

	return contract_quote.Quote{
		Ticker:    strings.ToUpper(sym),
		Price:     price,
		Currency:  "USD", // stooq não retorna currency; assumimos USD para tickers .US
		Timestamp: ts,
	}, nil
}

// Garantia de interface
var _ contract_quote.Provider = (*Provider)(nil)
