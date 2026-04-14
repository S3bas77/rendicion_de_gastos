package utils

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// QueryString obtiene el primer valor para 'key' desde el contexto.
// Devuelve (valor, true) si existe, en caso contrario ("", false).
func QueryString(ctx context.Context, key string) (string, bool) {
	q := collectQueryValues(ctx)
	if q == nil {
		return "", false
	}

	// 1) Búsqueda exacta
	if vs, ok := q[key]; ok && len(vs) > 0 {
		return strings.TrimSpace(vs[0]), true
	}
	// 2) Fallback: clave en minúsculas (útil si alguien normaliza keys)
	lk := strings.ToLower(key)
	if vs, ok := q[lk]; ok && len(vs) > 0 {
		return strings.TrimSpace(vs[0]), true
	}
	return "", false
}

// QueryInt obtiene un parámetro como entero (base 10).
// Si no existe o no es numérico, retorna (0, false).
func QueryInt(ctx context.Context, key string) (int, bool) {
	s, ok := QueryString(ctx, key)
	if !ok || s == "" {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return n, true
}

// --- helpers ---

// collectQueryValues intenta extraer url.Values desde el contexto
// en este orden:
//  1. ctx.Value("query") como url.Values
//  2. ctx.Value("http.request") como *http.Request → req.URL.Query()
//  3. ctx.Value("query") como map[string]string o map[string]any
func collectQueryValues(ctx context.Context) url.Values {
	// Caso 1: url.Values directo
	if v := ctx.Value("query"); v != nil {
		if q, ok := v.(url.Values); ok && q != nil {
			return q
		}
	}

	// Caso 2: *http.Request inyectado
	if r := ctx.Value("http.request"); r != nil {
		if req, ok := r.(*http.Request); ok && req != nil && req.URL != nil {
			return req.URL.Query()
		}
	}

	// Caso 3: map[string]string
	if v := ctx.Value("query"); v != nil {
		switch m := v.(type) {
		case map[string]string:
			out := make(url.Values, len(m))
			for k, s := range m {
				out[k] = []string{s}
			}
			return out
		case map[string]any:
			out := make(url.Values, len(m))
			for k, a := range m {
				switch t := a.(type) {
				case string:
					out[k] = []string{t}
				case []string:
					out[k] = append(out[k], t...)
				case int:
					out[k] = []string{strconv.Itoa(t)}
				case int64:
					out[k] = []string{strconv.FormatInt(t, 10)}
				case float64:
					// sin formateo especial: entero si aplica, si no, tal cual
					if t == float64(int64(t)) {
						out[k] = []string{strconv.FormatInt(int64(t), 10)}
					} else {
						out[k] = []string{strconv.FormatFloat(t, 'f', -1, 64)}
					}
				case bool:
					out[k] = []string{strconv.FormatBool(t)}
				default:
					// ignorar tipos no soportados
				}
			}
			return out
		}
	}

	// Nada encontrado
	return nil
}
