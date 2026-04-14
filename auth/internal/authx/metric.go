package authx

import (
	"context"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type Metrics struct {
	rdb *redis.Client
}

func NewMetrics(rdb *redis.Client) *Metrics {
	return &Metrics{rdb: rdb}
}

// Middleware: incrementa contadores después de autenticar
func (m *Metrics) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next() // ejecuta la request primero; si prefieres contar antes, mueve este bloque arriba

		user, _ := c.Get("basic_user")
		comp, _ := c.Get("component")

		userStr, _ := user.(string)
		compStr, _ := comp.(string)
		if compStr == "" && userStr != "" {
			compStr = userStr
		}
		if compStr == "" { // sin basic auth (ej: /health)
			return
		}

		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		day := time.Now().Format("2006-01-02")

		ctx := c.Request.Context()
		pipe := m.rdb.Pipeline()

		// sets para explorar luego
		pipe.SAdd(ctx, "metrics:users", compStr)
		pipe.SAdd(ctx, "metrics:paths", path)
		pipe.SAdd(ctx, "metrics:day:"+day+":users", compStr)

		// contadores
		pipe.Incr(ctx, "metrics:total:user:"+compStr)
		pipe.Incr(ctx, "metrics:day:"+day+":user:"+compStr)
		pipe.Incr(ctx, "metrics:day:"+day+":user:"+compStr+":path:"+path)

		_, _ = pipe.Exec(ctx)
	}
}

type Totals struct {
	Component string `json:"component"`
	Count     int64  `json:"count"`
}

func (m *Metrics) Totals(ctx context.Context) ([]Totals, error) {
	us, err := m.rdb.SMembers(ctx, "metrics:users").Result()
	if err != nil {
		return nil, err
	}
	out := make([]Totals, 0, len(us))
	for _, u := range us {
		n, _ := m.rdb.Get(ctx, "metrics:total:user:"+u).Int64()
		out = append(out, Totals{Component: u, Count: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out, nil
}

func (m *Metrics) TotalsByDay(ctx context.Context, day string) ([]Totals, error) {
	us, err := m.rdb.SMembers(ctx, "metrics:day:"+day+":users").Result()
	if err != nil {
		return nil, err
	}
	out := make([]Totals, 0, len(us))
	for _, u := range us {
		n, _ := m.rdb.Get(ctx, "metrics:day:"+day+":user:"+u).Int64()
		out = append(out, Totals{Component: u, Count: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out, nil
}
