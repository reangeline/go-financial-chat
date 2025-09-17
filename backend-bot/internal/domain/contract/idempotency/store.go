package contract_idem

import (
	"context"
	"errors"
	"time"
)

var ErrNoAuth = errors.New("idempotency store: noauth")

type Store interface {
	Reserve(ctx context.Context, key string, ttl time.Duration) (ok bool, err error)
	Done(ctx context.Context, key string) error
	Close() error
}
