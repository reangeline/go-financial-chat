// backend-bot/internal/domain/contract/bot/processor.go
package contract_bot

// ProcessResult indica ao runner como tratar o delivery após o processamento.
type ProcessResult int

const (
	// ProcessOK => ACK no delivery (não reentregar).
	ProcessOK ProcessResult = iota
	// ProcessTransientFailure => NACK com requeue.
	ProcessTransientFailure
)

// StockCommandProcessor mantém assinatura genérica para acoplar com runners genéricos.
// - jobCtx: normalmente será um context.Context (mas mantemos interface{} para flexibilidade).
// - job: normalmente será contract_job.StockCommandJob (assert no processor/runner).
type StockCommandProcessor interface {
	Process(jobCtx interface{}, job interface{}) (ProcessResult, error)
}
