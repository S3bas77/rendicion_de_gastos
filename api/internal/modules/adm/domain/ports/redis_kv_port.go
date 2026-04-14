package ports

import "time"

// RedisKVPort define operaciones básicas de KV necesarias para tokens
type RedisKVPort interface {
	// Guarda un valor con TTL
	SetEx(ctx interface{}, key string, value string, ttl time.Duration) error
	// Obtiene un valor (string) por key
	Get(ctx interface{}, key string) (string, error)
	// Elimina una key
	Del(ctx interface{}, key string) error
}
