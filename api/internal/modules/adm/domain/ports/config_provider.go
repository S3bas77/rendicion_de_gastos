package ports

type RedisConfigProvider interface {
	GetString(key string) (string, error)
	GetInt64(key string) (int64, error)
}
