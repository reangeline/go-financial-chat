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

func (s *RedisIdemStore) Reserve(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	fmt.Println("reserve xx")
	ok, err := s.rdb.SetNX(ctx, s.key(key), "1", ttl).Result()
	if err != nil {
		if err.Error() == "NOAUTH Authentication required." {
			return false, contract.ErrNoAuth
		}

		return false, err
	}

	return ok, nil
}

func (s *RedisIdemStore) Done(ctx context.Context, key string) error {
	return nil
}

func (s *RedisIdemStore) Close() error {
	return s.rdb.Close()
}

var _ contract.Store = (*RedisIdemStore)(nil)
