package utils

import (
	"crypto/rand"
	"encoding/hex"
	"strings"

	"github.com/gin-gonic/gin"
)

func genID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Agrega/propaga X-Request-ID y lo guarda en contexto como "trace_id"
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader("X-Request-ID")
		if strings.TrimSpace(rid) == "" {
			rid = genID()
		}
		c.Set("trace_id", rid)
		c.Writer.Header().Set("X-Request-ID", rid)
		c.Next()
	}
}
