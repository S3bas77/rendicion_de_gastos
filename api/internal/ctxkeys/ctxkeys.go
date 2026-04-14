// pkg/ctxkeys/ctxkeys.go
package ctxkeys

import "context"

// un único tipo no exportado para las keys
type ctxKey string

const (
	keyTZ         ctxKey = "tz"
	DisbursementQ ctxKey = "disbursement.q"
	keyUserID     ctxKey = "user.id"
)

// Guarda TZ en contexto
func WithTZ(ctx context.Context, tz string) context.Context {
	return context.WithValue(ctx, keyTZ, tz)
}

// Lee TZ del contexto
func TZ(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(keyTZ).(string)
	return v, ok
}

// Guarda el ID de usuario autenticado
func WithUserID(ctx context.Context, userID int) context.Context {
	return context.WithValue(ctx, keyUserID, userID)
}

// Lee el ID de usuario autenticado
func UserID(ctx context.Context) (int, bool) {
	v := ctx.Value(keyUserID)
	if v == nil {
		return 0, false
	}

	switch n := v.(type) {
	case int:
		return n, true
	case int32:
		return int(n), true
	case int64:
		return int(n), true
	default:
		return 0, false
	}
}
