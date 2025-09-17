package contract_bot

type ProcessResult int

const (
	ProcessOK ProcessResult = iota
	ProcessTransientFailure
)

type StockCommandProcessor interface {
	Process(jobCtx interface{}, job interface{}) (ProcessResult, error)
}
