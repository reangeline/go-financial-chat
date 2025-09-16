package redisidem

import (
	"time"

	contract_idem "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/idempotency"
	"github.com/redis/go-redis/v9"
	"golang.org/x/net/context"
)

type Store struct {
	rdb *redis.Client
	ns  string
}

func NewStore(rdb *redis.Client, namespace string) *Store {
	if namespace == "" {
		namespace = "idem"
	}
	return &Store{rdb: rdb, ns: namespace}
}

func (s *Store) key(k string) string {
	return s.ns + ":" + k
}

// Reserve usa SET NX com TTL
func (s *Store) Reserve(key string, ttl time.Duration) (bool, error) {
	ctx := context.Background()
	ok, err := s.rdb.SetNX(ctx, s.key(key), "1", ttl).Result()
	return ok, err
}

func (s *Store) Done(key string) error {
	// opcional: manter até expirar; se quiser apagar:
	// return s.rdb.Del(context.Background(), s.key(key)).Err()
	return nil
}

var _ contract_idem.Store = (*Store)(nil)
