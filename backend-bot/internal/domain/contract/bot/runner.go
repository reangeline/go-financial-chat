package contract_bot

import "context"

type Runner interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}
