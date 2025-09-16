// backend-bot/internal/infra/idempotency/redis_store.go
package redisidem

import (
	"context"
	"fmt"
	"time"

	contract "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/idempotency"
	"github.com/redis/go-redis/v9"
)

type RedisIdemStore struct {
	rdb *redis.Client
	ns  string
}

func NewRedisIdemStore(rdb *redis.Client, namespace string) *RedisIdemStore {
	if namespace == "" {
		namespace = "idem"
	}
	return &RedisIdemStore{rdb: rdb, ns: namespace}
}

func (s *RedisIdemStore) key(k string) string {
	return s.ns + ":" + k
}

// Reserve usa SET NX com TTL. Retorna false se a chave já existe.
// Se o Redis retornar erro de permissão/autenticação, retornamos ErrNoAuth.
func (s *RedisIdemStore) Reserve(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	fmt.Println("reserve xx")
	ok, err := s.rdb.SetNX(ctx, s.key(key), "1", ttl).Result()
	if err != nil {
		// Interpretação de erro permanente
		if err.Error() == "NOAUTH Authentication required." {
			fmt.Println("erro NOA")
			return false, contract.ErrNoAuth
		}
		fmt.Println("erro NOA222")

		return false, err
	}

	fmt.Println("aquicccc", ok)
	return ok, nil
}

// Done marca a chave como concluída.
// Aqui é no-op (deixamos a chave expirar), mas poderíamos remover se necessário.
func (s *RedisIdemStore) Done(ctx context.Context, key string) error {
	// return s.rdb.Del(ctx, s.key(key)).Err()
	return nil
}

// Close libera conexões do Redis.
func (s *RedisIdemStore) Close() error {
	return s.rdb.Close()
}

// Garante que implementa a interface
var _ contract.Store = (*RedisIdemStore)(nil)
