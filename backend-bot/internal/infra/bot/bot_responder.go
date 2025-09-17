package bot

import (
	"context"
	"errors"
	"fmt"
	"time"

	contract_idem "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/idempotency"
	contract_job "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/job"
	contract_quote "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/quote"
)

type BotResponder interface {
	Respond(ctx context.Context, roomID, botUserID, correlationID, text, ticker string) error
}

const BotResultRoutingKey = "bot.stock.result"

type StockProcessor struct {
	quotes    contract_quote.Provider
	idem      contract_idem.Store
	responder BotResponder
	botUserID string

	idemTTL  time.Duration
	priceFmt func(float64) string
	timeFmt  func(time.Time) string
}

func NewStockProcessor(
	q contract_quote.Provider,
	idem contract_idem.Store,
	responder BotResponder,
	botUserID string,
) *StockProcessor {
	return &StockProcessor{
		quotes:    q,
		idem:      idem,
		responder: responder,
		botUserID: botUserID,
		idemTTL:   10 * time.Minute,
		priceFmt:  func(f float64) string { return fmt.Sprintf("%.2f", f) },
		timeFmt:   func(t time.Time) string { return t.UTC().Format(time.RFC3339) },
	}
}

func (p *StockProcessor) Process(ctx context.Context, job contract_job.StockCommandJob) (bool, bool, error) {

	key := "stock:" + job.OriginalMessageID

	ok, err := p.idem.Reserve(ctx, key, p.idemTTL)
	if err != nil {
		if errors.Is(err, contract_idem.ErrNoAuth) {
			fmt.Printf("[processor] idempotency NOAUTH key=%s err=%v\n", key, err)
			return false, false, err
		}

		fmt.Printf("[processor] idempotency error key=%s err=%v\n", key, err)
		return false, true, err
	}

	if !ok {
		fmt.Printf("[processor] idempotency HIT key=%s (skipping)\n", key)
		return true, false, nil
	}

	q, err := p.quotes.GetQuote(job.Ticker)
	if err != nil {
		switch {
		case errors.Is(err, contract_quote.ErrNotFound):
			fmt.Println(err)
			text := fmt.Sprintf("Não encontrei cotação para %s.", job.Ticker)
			if rerr := p.responder.Respond(ctx, job.RoomID, p.botUserID, job.OriginalMessageID, text, job.Ticker); rerr != nil {
				return false, true, rerr
			}
			_ = p.idem.Done(ctx, key)
			return true, false, nil

		case errors.Is(err, contract_quote.ErrTransient):
			return false, true, err

		default:
			return false, true, err
		}
	}

	text := fmt.Sprintf("%s quote is $%s per share (at %s).",
		q.Ticker, p.priceFmt(q.Price), p.timeFmt(q.Timestamp),
	)

	if rerr := p.responder.Respond(ctx, job.RoomID, p.botUserID, job.OriginalMessageID, text, q.Ticker); rerr != nil {
		return false, true, rerr
	}

	_ = p.idem.Done(ctx, key)
	return true, false, nil
}
