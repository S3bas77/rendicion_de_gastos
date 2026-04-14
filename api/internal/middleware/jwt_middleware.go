// internal/middleware/jwt_middleware.go
package middleware

import (
	"context"
	"net/http"
	"strings"

	"GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/utils"
)

type contextKey string

const (
	UsuarioIDKey contextKey = "usuario_id"
	// opcional: si quieres guardar también username en tu context local
	UsernameKey contextKey = "username"
)

func JWTMiddleware(jwtSvc ports.TokenServicePort) func(http.Handler) http.Handler {
	// Prefijos/rutas públicas que NO requieren JWT
	publicPrefixes := []string{
		"/swagger/",
		"/metrics",
		"/health",
		"/api/v1/admin/usuario/login",
		"/api/v1/admin/auth/password-reset",
		"/api/v1/admin/auth/google",
		"/api/v1/admin/usuario/refresh",
		"/api/v1/sap/sap/vendor-payment/cancel", // 👈 intercambio Google → TU JWT (público)
		"/api/v1/admin/send-expiration-notification",
		"/api/v1/admin/send-task-email",
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1) Preflight CORS pasa sin validar
			if r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			// 2) Saltar si la ruta es pública
			path := r.URL.Path
			for _, p := range publicPrefixes {
				if strings.HasPrefix(path, p) {
					next.ServeHTTP(w, r)
					return
				}
			}

			// 3) Requiere autenticación
			auth := strings.TrimSpace(r.Header.Get("Authorization"))
			if !strings.HasPrefix(strings.ToLower(auth), "bearer ") {
				http.Error(w, "Falta token Bearer", http.StatusUnauthorized)
				return
			}
			tokenStr := strings.TrimSpace(auth[len("Bearer "):])
			if tokenStr == "" {
				http.Error(w, "Token vacío", http.StatusUnauthorized)
				return
			}

			// 4) Validar tu JWT
			claims, err := jwtSvc.ValidateToken(tokenStr)
			if err != nil {
				http.Error(w, "Token inválido o expirado", http.StatusUnauthorized)
				return
			}

			// 5) Inyectar datos al contexto
			ctx := r.Context()
			// a) tus claves locales (si alguien las usa)
			ctx = context.WithValue(ctx, UsuarioIDKey, claims.ID)
			// b) claves usadas por utilidades/common (si usas utils.UserIDFromContext)
			ctx = utils.WithUserID(ctx, uint(claims.ID))
			if claims.Username != "" {
				ctx = context.WithValue(ctx, UsernameKey, claims.Username)
				ctx = utils.WithUsername(ctx, claims.Username)
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
