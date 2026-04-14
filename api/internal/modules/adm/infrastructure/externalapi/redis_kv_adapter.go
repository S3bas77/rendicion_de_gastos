// internal/modules/adm/infra/redis/redis_kv_adapter.go
package infrastructure

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisKVAdapter struct {
	Client *redis.Client
}

func NewRedisKVAdapter(client *redis.Client) *RedisKVAdapter {
	return &RedisKVAdapter{Client: client}
}

func (a *RedisKVAdapter) SetEx(ctx interface{}, key, value string, ttl time.Duration) error {
	return a.Client.SetEx(ctxOrBg(ctx), key, value, ttl).Err()
}

func (a *RedisKVAdapter) Get(ctx interface{}, key string) (string, error) {
	return a.Client.Get(ctxOrBg(ctx), key).Result()
}

func (a *RedisKVAdapter) Del(ctx interface{}, key string) error {
	return a.Client.Del(ctxOrBg(ctx), key).Err()
}

func ctxOrBg(ctx interface{}) context.Context {
	if c, ok := ctx.(context.Context); ok && c != nil {
		return c
	}
	return context.Background()
}
