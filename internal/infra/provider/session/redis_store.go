package provider_session

import (
	"context"
	"encoding/json"
	"time"

	contract "github.com/reangeline/go-financial-chat/internal/domain/contract/auth"
	"github.com/redis/go-redis/v9"
)

type RedisSessionStore struct {
	rdb *redis.Client
}

func NewRedisSessionStore(rdb *redis.Client) *RedisSessionStore { return &RedisSessionStore{rdb: rdb} }

func (s *RedisSessionStore) key(id string) string { return "sess:" + id }

func (s *RedisSessionStore) Create(sess contract.SessionInterface) error {
	b, _ := json.Marshal(sess)
	ttl := time.Until(sess.ExpiresAt)
	return s.rdb.Set(context.Background(), s.key(sess.ID), b, ttl).Err()
}

func (s *RedisSessionStore) Get(id string) (contract.SessionInterface, error) {
	b, err := s.rdb.Get(context.Background(), s.key(id)).Bytes()
	if err != nil {
		return contract.SessionInterface{}, err
	}
	var sess contract.SessionInterface
	_ = json.Unmarshal(b, &sess)
	return sess, nil
}

func (s *RedisSessionStore) Update(sess contract.SessionInterface) error {
	return s.Create(sess) // sobrescreve e renova TTL
}

func (s *RedisSessionStore) Revoke(id string) error {
	return s.rdb.Del(context.Background(), s.key(id)).Err()
}
