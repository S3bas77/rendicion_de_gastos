package config

import (
	"GoTest/internal/modules/adm/domain/models"
	"sync"
)

type ParamCache struct {
	mu         sync.RWMutex
	parametros map[string]models.Parametros
}

var globalCache *ParamCache

func InitParamCache(params []models.Parametros) {
	cache := make(map[string]models.Parametros)
	for _, p := range params {
		cache[p.Codigo] = p
	}

	globalCache = &ParamCache{
		parametros: cache,
	}
}

func GetParametro(codigo string) (models.Parametros, bool) {
	globalCache.mu.RLock()
	defer globalCache.mu.RUnlock()
	val, ok := globalCache.parametros[codigo]
	return val, ok
}

func Reload(params []models.Parametros) {
	globalCache.mu.Lock()
	defer globalCache.mu.Unlock()

	cache := make(map[string]models.Parametros)
	for _, p := range params {
		cache[p.Codigo] = p
	}
	globalCache.parametros = cache
}
