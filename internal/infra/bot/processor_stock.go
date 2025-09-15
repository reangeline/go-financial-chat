package bot

import (
	"context"
	"errors"
	"fmt"
	"time"

	contract_bot "github.com/reangeline/go-financial-chat/internal/domain/contract/bot"
	contract_idem "github.com/reangeline/go-financial-chat/internal/domain/contract/idempotency"
	contract_job "github.com/reangeline/go-financial-chat/internal/domain/contract/job"
	contract_quote "github.com/reangeline/go-financial-chat/internal/domain/contract/quote"
)

type StockProcessor struct {
	quotes    contract_quote.Provider
	idem      contract_idem.Store
	responder contract_bot.BotResponder // << trocado
	botUserID string
	idemTTL   time.Duration
	priceFmt  func(float64) string
	timeFmt   func(time.Time) string
}

func NewStockProcessor(
	q contract_quote.Provider,
	idem contract_idem.Store,
	responder contract_bot.BotResponder, // << trocado
	botUserID string,
) *StockProcessor {
	return &StockProcessor{
		quotes:    q,
		idem:      idem,
		responder: responder, // << trocado
		botUserID: botUserID,
		idemTTL:   10 * time.Minute,
		priceFmt:  func(f float64) string { return fmt.Sprintf("%.2f", f) },
		timeFmt:   func(t time.Time) string { return t.UTC().Format(time.RFC3339) },
	}
}

func (p *StockProcessor) Process(ctx context.Context, job contract_job.StockCommandJob) (contract_bot.ProcessResult, error) {
	// 1) Idempotência
	key := "stock:" + job.OriginalMessageID
	ok, err := p.idem.Reserve(key, p.idemTTL)
	if err != nil {
		return contract_bot.ProcessTransientFailure, err
	}
	if !ok {
		return contract_bot.ProcessOK, nil
	}

	// 2) Cotação
	q, err := p.quotes.GetQuote(job.Ticker)
	if err != nil {
		switch {
		case errors.Is(err, contract_quote.ErrNotFound):
			// resposta amigável
			resp := fmt.Sprintf("Não encontrei cotação para %s.", job.Ticker)
			if _, werr := p.responder.Respond(job.RoomID, p.botUserID, resp); werr != nil { // << trocado
				return contract_bot.ProcessTransientFailure, werr
			}
			return contract_bot.ProcessOK, nil
		case errors.Is(err, contract_quote.ErrTransient):
			return contract_bot.ProcessTransientFailure, err
		default:
			return contract_bot.ProcessTransientFailure, err
		}
	}

	// 3) Mensagem final
	resp := fmt.Sprintf("%s quote is $%s per share (at %s).",
		q.Ticker, p.priceFmt(q.Price), p.timeFmt(q.Timestamp),
	)

	// 4) Persistir (+ opcional broadcast via responder)
	if _, err := p.responder.Respond(job.RoomID, p.botUserID, resp); err != nil { // << trocado
		return contract_bot.ProcessTransientFailure, err
	}

	_ = p.idem.Done(key)
	return contract_bot.ProcessOK, nil
}

var _ contract_bot.StockCommandProcessor = (*StockProcessor)(nil)
