package authx

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

type BasicUser struct {
	User      string `json:"user"`
	Pass      string `json:"pass"`
	Component string `json:"component,omitempty"`
}

type basicAuthDB struct {
	byUser map[string]BasicUser
}

// retrocompatibilidad: si no hay AUTH_BASIC_USERS, usa AUTH_BASIC_USER/PASS
func loadBasicUsersFromEnv() *basicAuthDB {
	out := &basicAuthDB{byUser: map[string]BasicUser{}}

	// 1) Intentar JSON
	if raw := strings.TrimSpace(os.Getenv("AUTH_BASIC_USERS")); raw != "" {
		var arr []BasicUser
		if strings.HasPrefix(raw, "[") {
			_ = json.Unmarshal([]byte(raw), &arr)
		} else {
			// 2) Intentar CSV: user:pass[:component],user2:pass2[:component2]
			for _, part := range strings.Split(raw, ",") {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}
				cols := strings.Split(part, ":")
				if len(cols) >= 2 {
					u := BasicUser{User: cols[0], Pass: cols[1]}
					if len(cols) >= 3 && strings.TrimSpace(cols[2]) != "" {
						u.Component = cols[2]
					}
					arr = append(arr, u)
				}
			}
		}
		for _, u := range arr {
			if strings.TrimSpace(u.User) == "" || strings.TrimSpace(u.Pass) == "" {
				continue
			}
			if strings.TrimSpace(u.Component) == "" {
				u.Component = u.User
			}
			out.byUser[u.User] = u
		}
	}

	if len(out.byUser) > 0 {
		return out
	}

	// 3) Fallback a AUTH_BASIC_USER/PASS (uno solo)
	u := strings.TrimSpace(os.Getenv("AUTH_BASIC_USER"))
	p := strings.TrimSpace(os.Getenv("AUTH_BASIC_PASS"))
	if u != "" && p != "" {
		out.byUser[u] = BasicUser{User: u, Pass: p, Component: u}
	}
	return out
}

// BasicAuthMulti valida múltiples usuarios y setea en contexto:
// - "basic_user": nombre de usuario
// - "component":  nombre lógico del componente (si no viene, = usuario)
func BasicAuthMulti() gin.HandlerFunc {
	db := loadBasicUsersFromEnv()
	return func(c *gin.Context) {
		ah := c.GetHeader("Authorization")
		if !strings.HasPrefix(ah, "Basic ") {
			c.Header("WWW-Authenticate", "Basic realm=\"restricted\"")
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		blob, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(ah, "Basic "))
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		parts := strings.SplitN(string(blob), ":", 2)
		if len(parts) != 2 {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		user, pass := parts[0], parts[1]

		rec, ok := db.byUser[user]
		if !ok {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		if subtle.ConstantTimeCompare([]byte(rec.Pass), []byte(pass)) != 1 {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		c.Set("basic_user", rec.User)
		if strings.TrimSpace(rec.Component) != "" {
			c.Set("component", rec.Component)
		} else {
			c.Set("component", rec.User)
		}

		c.Next()
	}
}
