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

// BotResponder publica a resposta do bot (ex.: via RabbitMQ para o backend-chat).
type BotResponder interface {
	Respond(ctx context.Context, roomID, botUserID, correlationID, text, ticker string) error
}

// BotResultRoutingKey é a routing key padrão para publicar respostas do bot.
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

// Process executa o comando /stock=:
//   - sucesso               → (ack=true,  requeue=false, err=nil)
//   - not found (tratável)  → (ack=true,  requeue=false, err=nil)   // envia msg amigável
//   - erro transitório      → (ack=false, requeue=true,  err!=nil)
//   - erro inesperado       → (ack=false, requeue=true,  err!=nil)
func (p *StockProcessor) Process(ctx context.Context, job contract_job.StockCommandJob) (bool, bool, error) {
	// 1) Idempotência por mensagem original

	key := "stock:" + job.OriginalMessageID

	fmt.Println("xxxxxxxx")

	ok, err := p.idem.Reserve(ctx, key, p.idemTTL)
	if err != nil {
		// erro permanente de auth → não requeue (evita loop infinito)
		if errors.Is(err, contract_idem.ErrNoAuth) {
			fmt.Printf("[processor] idempotency NOAUTH key=%s err=%v\n", key, err)
			return false, false, err
		}
		// outros erros podem ser transitórios → requeue
		fmt.Printf("[processor] idempotency error key=%s err=%v\n", key, err)
		return false, true, err
	}

	if !ok {
		// já processado recentemente (mesma OriginalMessageID dentro do TTL)
		fmt.Printf("[processor] idempotency HIT key=%s (skipping)\n", key)
		return true, false, nil
	}

	// 2) Buscar cotação
	q, err := p.quotes.GetQuote(job.Ticker)
	if err != nil {
		switch {
		case errors.Is(err, contract_quote.ErrNotFound):
			// Ticker inexistente → responder de forma amigável e ACK
			fmt.Println(err)
			text := fmt.Sprintf("Não encontrei cotação para %s.", job.Ticker)
			if rerr := p.responder.Respond(ctx, job.RoomID, p.botUserID, job.OriginalMessageID, text, job.Ticker); rerr != nil {
				// falha ao responder → requeue
				return false, true, rerr
			}
			_ = p.idem.Done(ctx, key)
			return true, false, nil

		case errors.Is(err, contract_quote.ErrTransient):
			// Erro transitório do provider → requeue
			return false, true, err

		default:
			// Erro inesperado → requeue
			return false, true, err
		}
	}

	// 3) Formatar e responder
	text := fmt.Sprintf("%s quote is $%s per share (at %s).",
		q.Ticker, p.priceFmt(q.Price), p.timeFmt(q.Timestamp),
	)

	if rerr := p.responder.Respond(ctx, job.RoomID, p.botUserID, job.OriginalMessageID, text, q.Ticker); rerr != nil {
		// se não conseguimos publicar a resposta, tente requeue
		return false, true, rerr
	}

	_ = p.idem.Done(ctx, key)
	return true, false, nil
}
