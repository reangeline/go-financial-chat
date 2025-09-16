package contract_idem

// backend-bot/internal/domain/contract/idempotency/store.go

import (
	"context"
	"errors"
	"time"
)

// ErrNoAuth indica falha permanente de autenticação/permissão no backend do store.
// Use para NÃO reenqueuear a mensagem (NACK requeue=false).
var ErrNoAuth = errors.New("idempotency store: noauth")

// Store define operações de idempotência.
// Implementações típicas: Redis (SET NX + TTL).
type Store interface {
	// Reserve tenta reservar a chave por TTL.
	// Retorna ok=false quando a chave já existe (já processado/em processamento).
	// Em caso de erro permanente de auth, deve retornar ErrNoAuth.
	Reserve(ctx context.Context, key string, ttl time.Duration) (ok bool, err error)

	// Done sinaliza conclusão do processamento para a chave.
	// Implementações podem ser no-op (deixar expirar) ou apagar a chave.
	Done(ctx context.Context, key string) error

	// Close libera recursos externos (ex.: conexões).
	// Pode ser no-op em implementações que não precisam.
	Close() error
}
