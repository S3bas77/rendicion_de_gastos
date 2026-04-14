package authx

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

func redisKeySession(id int64) string { return fmt.Sprintf("auth:session:%d", id) }
func redisKeyLock(id int64) string    { return fmt.Sprintf("auth:lock:%d", id) }

// --- claves por NOMBRE ---
func normName(name string) string {
	n := strings.TrimSpace(strings.ToLower(name))
	n = strings.ReplaceAll(n, " ", "_")
	return n
}
func redisKeySessionName(name string) string {
	return fmt.Sprintf("auth:session:name:%s", normName(name))
}
func redisKeyLockName(name string) string { return fmt.Sprintf("auth:lock:name:%s", normName(name)) }

type SessionStore struct {
	rds        *redis.Client
	DefaultTTL time.Duration // fallback si no se deduce exp
}

func NewSessionStore(rds *redis.Client) *SessionStore {
	return &SessionStore{rds: rds, DefaultTTL: 6 * time.Hour}
}

func (s *SessionStore) Get(ctx context.Context, id int64) (*SessionValue, time.Duration, error) {
	key := redisKeySession(id)
	p := s.rds.Pipeline()
	get := p.Get(ctx, key)
	ttl := p.TTL(ctx, key)
	_, err := p.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, 0, err
	}
	val, err := get.Result()
	if err == redis.Nil {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	var sv SessionValue
	if err := json.Unmarshal([]byte(val), &sv); err != nil {
		return nil, 0, err
	}
	return &sv, ttl.Val(), nil
}

func (s *SessionStore) Save(ctx context.Context, id int64, sv *SessionValue) error {
	key := redisKeySession(id)
	b, _ := json.Marshal(sv)
	ttl := s.DefaultTTL
	if sv.ExpiresAt != nil {
		d := time.Until(*sv.ExpiresAt)
		if d < 5*time.Second {
			d = 5 * time.Second
		}
		ttl = d
	}
	return s.rds.Set(ctx, key, b, ttl).Err()
}

func (s *SessionStore) TryLock(ctx context.Context, id int64, ttl time.Duration) (bool, error) {
	return s.rds.SetNX(ctx, redisKeyLock(id), "1", ttl).Result()
}
func (s *SessionStore) Unlock(ctx context.Context, id int64) {
	_ = s.rds.Del(ctx, redisKeyLock(id)).Err()
}

// ===== API por NOMBRE =====

func (s *SessionStore) GetByName(ctx context.Context, name string) (*SessionValue, time.Duration, error) {
	key := redisKeySessionName(name)
	p := s.rds.Pipeline()
	get := p.Get(ctx, key)
	ttl := p.TTL(ctx, key)
	_, err := p.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, 0, err
	}
	val, err := get.Result()
	if err == redis.Nil {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	var sv SessionValue
	if err := json.Unmarshal([]byte(val), &sv); err != nil {
		return nil, 0, err
	}
	return &sv, ttl.Val(), nil
}

func (s *SessionStore) SaveByName(ctx context.Context, name string, sv *SessionValue) error {
	key := redisKeySessionName(name)
	b, _ := json.Marshal(sv)
	ttl := s.DefaultTTL
	if sv.ExpiresAt != nil {
		d := time.Until(*sv.ExpiresAt)
		if d < 5*time.Second {
			d = 5 * time.Second
		}
		ttl = d
	}
	return s.rds.Set(ctx, key, b, ttl).Err()
}

func (s *SessionStore) TryLockByName(ctx context.Context, name string, ttl time.Duration) (bool, error) {
	return s.rds.SetNX(ctx, redisKeyLockName(name), "1", ttl).Result()
}
func (s *SessionStore) UnlockByName(ctx context.Context, name string) {
	_ = s.rds.Del(ctx, redisKeyLockName(name)).Err()
}

func (s *SessionStore) DeleteByID(ctx context.Context, id int64) error {
	keys := []string{redisKeySession(id), redisKeyLock(id)}
	if err := s.rds.Del(ctx, keys...).Err(); err != nil && err != redis.Nil {
		return err
	}
	return nil
}

// Elimina la sesión (y el lock) asociados a un nombre
func (s *SessionStore) DeleteByName(ctx context.Context, name string) error {
	keys := []string{redisKeySessionName(name), redisKeyLockName(name)}
	if err := s.rds.Del(ctx, keys...).Err(); err != nil && err != redis.Nil {
		return err
	}
	return nil
}

// Helper opcional: limpia ambas variantes de una fuente conocida
func (s *SessionStore) DeleteSourceCache(ctx context.Context, id int64, name string) {
	_ = s.DeleteByID(ctx, id)
	if strings.TrimSpace(name) != "" {
		_ = s.DeleteByName(ctx, name)
	}
}
