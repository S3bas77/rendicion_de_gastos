// filter/or_like.go
package filter

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type FieldSpec struct {
	Name string
	Type FieldType
}

// Busca por q: OR entre columnas, AND entre tokens.
// Texto -> ILIKE; números/bools/fechas -> igualdad con CAST en SQL.
// Para Date/Time, un token YYYY-MM-DD filtra por el DÍA (col::date = ?::date).
func ApplyGlobalSearch(db *gorm.DB, term string, fields []FieldSpec) *gorm.DB {
	term = strings.TrimSpace(term)
	if term == "" || len(fields) == 0 {
		return db
	}

	tokens := strings.Fields(term) // AND entre tokens

	for _, tok := range tokens {
		like := "%" + escapeLike(tok) + "%"
		var ors []string
		var args []any

		// Detectar fecha (varios formatos) o timestamp (RFC3339 básico / “YYYY-MM-DD HH:MM:SS”)
		if dStr, ok := parseDateToken(tok); ok {
			// Si el token es una FECHA, armamos clausulas por día
			for _, f := range fields {
				col := sanitizeField(f.Name)
				switch f.Type {
				case Date, Time:
					// Comparación por DÍA (sirve para date y timestamp)
					ors = append(ors, fmt.Sprintf("CAST(%s AS date) = ?::date", col))
					args = append(args, dStr) // param string
				case String:
					// También permite buscar esa fecha como texto si corresponde (ej. en title)
					ors = append(ors, fmt.Sprintf("%s ILIKE ?", col))
					args = append(args, like)
				default:
					// otros tipos: no aportan nada para una fecha
				}
			}
		} else if tsStr, ok := parseTimestampToken(tok); ok {
			// Si el token parece TIMESTAMP (RFC3339 o "YYYY-MM-DD HH:MM:SS")
			for _, f := range fields {
				col := sanitizeField(f.Name)
				switch f.Type {
				case Time:
					// Igualdad exacta a nivel timestamp
					ors = append(ors, fmt.Sprintf("%s = ?::timestamptz", col))
					args = append(args, tsStr)
					// Además, por día
					ors = append(ors, fmt.Sprintf("CAST(%s AS date) = ?::date", col))
					args = append(args, tsStr[:10]) // YYYY-MM-DD
				case Date:
					// Columnas date: comparar por día derivado del timestamp
					ors = append(ors, fmt.Sprintf("%s = ?::date", col))
					args = append(args, tsStr[:10])
				case String:
					ors = append(ors, fmt.Sprintf("%s ILIKE ?", col))
					args = append(args, like)
				}
			}
		} else {
			// Token NO es fecha/timestamp: usa reglas normales (texto/números/bools)
			for _, f := range fields {
				col := sanitizeField(f.Name)
				switch f.Type {
				case String:
					ors = append(ors, fmt.Sprintf("%s ILIKE ?", col))
					args = append(args, like)
				case Integer:
					if nStr, ok := toIntString(tok); ok {
						ors = append(ors, fmt.Sprintf("%s = ?::int", col))
						args = append(args, nStr)
					}
				case Float, Decimal:
					if fStr, ok := toFloatString(tok); ok {
						ors = append(ors, fmt.Sprintf("%s = ?::numeric", col))
						args = append(args, fStr)
					}
				case Boolean:
					if bStr, ok := toBoolString(tok); ok {
						ors = append(ors, fmt.Sprintf("%s = ?::boolean", col))
						args = append(args, bStr)
					}
				case Date, Time:
					// si el token no es fecha, no aplicar nada a estos tipos
				default:
					// por seguridad, como texto
					ors = append(ors, fmt.Sprintf("%s ILIKE ?", col))
					args = append(args, like)
				}
			}
		}

		if len(ors) > 0 {
			db = db.Where("("+strings.Join(ors, " OR ")+")", args...)
		}
	}

	return db
}

func ApplyGlobalSearchWithTZ(db *gorm.DB, term string, fields []FieldSpec, tz string) *gorm.DB {
	term = strings.TrimSpace(term)
	if term == "" || len(fields) == 0 {
		return db
	}
	if tz == "" {
		tz = "UTC"
	}

	tokens := strings.Fields(term)
	for _, tok := range tokens {
		like := "%" + escapeLike(tok) + "%"
		var ors []string
		var args []any

		// ¿es fecha?
		if dStr, ok := parseDateToken(tok); ok {
			for _, f := range fields {
				col := sanitizeField(f.Name)
				switch f.Type {
				case Time:
					// día local: (col AT TIME ZONE tz)::date = d
					ors = append(ors, fmt.Sprintf("( (%s AT TIME ZONE ?)::date = ?::date )", col))
					args = append(args, tz, dStr)
				case Date:
					// columnas date no tienen tz
					ors = append(ors, fmt.Sprintf("%s = ?::date", col))
					args = append(args, dStr)
				case String:
					ors = append(ors, fmt.Sprintf("%s ILIKE ?", col))
					args = append(args, like)
				}
			}
		} else {
			// resto igual que antes: ILIKE en texto, = en num/bool
			for _, f := range fields {
				col := sanitizeField(f.Name)
				switch f.Type {
				case String:
					ors = append(ors, fmt.Sprintf("%s ILIKE ?", col))
					args = append(args, like)
				case Integer:
					if nStr, ok := toIntString(tok); ok {
						ors = append(ors, fmt.Sprintf("%s = ?::int", col))
						args = append(args, nStr)
					}
				case Float, Decimal:
					if fStr, ok := toFloatString(tok); ok {
						ors = append(ors, fmt.Sprintf("%s = ?::numeric", col))
						args = append(args, fStr)
					}
				case Boolean:
					if bStr, ok := toBoolString(tok); ok {
						ors = append(ors, fmt.Sprintf("%s = ?::boolean", col))
						args = append(args, bStr)
					}
				case Date, Time:
					// si no es fecha, no aportamos nada aquí
				default:
					ors = append(ors, fmt.Sprintf("%s ILIKE ?", col))
					args = append(args, like)
				}
			}
		}
		if len(ors) > 0 {
			db = db.Where("("+strings.Join(ors, " OR ")+")", args...)
		}
	}
	return db
}

// --- helpers ---

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "%", "\\%")
	s = strings.ReplaceAll(s, "_", "\\_")
	return s
}

// Detecta YYYY-MM-DD, DD/MM/YYYY, YYYY/MM/DD y devuelve "YYYY-MM-DD"
func parseDateToken(tok string) (string, bool) {
	s := strings.TrimSpace(tok)
	layouts := []string{
		"2006-01-02",
		"02/01/2006",
		"2006/01/02",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t.Format("2006-01-02"), true
		}
	}
	return "", false
}

// Detecta timestamp RFC3339 o "YYYY-MM-DD HH:MM:SS"; devuelve string RFC3339 o "YYYY-MM-DDTHH:MM:SSZ"
func parseTimestampToken(tok string) (string, bool) {
	s := strings.TrimSpace(tok)
	// RFC3339 estándar
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.Format(time.RFC3339), true
	}
	// "YYYY-MM-DD HH:MM:SS" -> lo convertimos a Z (UTC) simple
	if t, err := time.Parse("2006-01-02 15:04:05", s); err == nil {
		return t.UTC().Format(time.RFC3339), true
	}
	return "", false
}

func toIntString(tok string) (string, bool) {
	if _, err := strconv.Atoi(strings.TrimSpace(tok)); err == nil {
		return strings.TrimSpace(tok), true
	}
	return "", false
}

func toFloatString(tok string) (string, bool) {
	if _, err := strconv.ParseFloat(strings.TrimSpace(tok), 64); err == nil {
		return strings.TrimSpace(tok), true
	}
	return "", false
}

func toBoolString(tok string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(tok)) {
	case "true", "1", "t", "yes", "y", "si", "sí":
		return "true", true
	case "false", "0", "f", "no", "n":
		return "false", true
	}
	return "", false
}
