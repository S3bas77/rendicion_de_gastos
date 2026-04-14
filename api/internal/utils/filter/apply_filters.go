package filter

import (
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

func ApplyFilters(db *gorm.DB, filters []FieldSearch) *gorm.DB {
	// Agrupar por campo + operador normalizado
	grouped := make(map[string][]FieldSearch)
	for _, f := range filters {
		op := strings.ToLower(strings.TrimSpace(f.Operator))
		if op == "" {
			op = "eq"
		}
		key := fmt.Sprintf("%s__%s", f.Field, op)
		grouped[key] = append(grouped[key], f)
	}

	for _, group := range grouped {
		f := group[0]
		field := sanitizeField(f.Field)
		op := strings.ToLower(strings.TrimSpace(f.Operator))
		if op == "" {
			op = "eq"
		}

		switch f.Type {
		case String, Integer, Float, Boolean, Date, Time, Decimal:
			switch op {
			case "in":
				// Si el parser ya puso []string en Value, úsalo directo
				if vs, ok := f.Value.([]string); ok && len(vs) > 0 {
					switch f.Type {
					case Integer:
						ints := toIntSlice(vs)
						if len(ints) > 0 {
							db = db.Where(fmt.Sprintf("%s IN (?)", field), ints)
						}
					case Float, Decimal:
						floats := toFloatSlice(vs)
						if len(floats) > 0 {
							db = db.Where(fmt.Sprintf("%s IN (?)", field), floats)
						}
					case Boolean:
						bools := toBoolSlice(vs)
						if len(bools) > 0 {
							db = db.Where(fmt.Sprintf("%s IN (?)", field), bools)
						}
					default:
						db = db.Where(fmt.Sprintf("%s IN (?)", field), vs) // []string
					}
					break
				}

				// Si no vino []string (casos raros), une repetidos + CSV
				vals := collectINValues(group, true)
				if len(vals) > 0 {
					switch f.Type {
					case Integer:
						ints := toIntSlice(vals)
						if len(ints) > 0 {
							db = db.Where(fmt.Sprintf("%s IN (?)", field), ints)
						}
					case Float, Decimal:
						floats := toFloatSlice(vals)
						if len(floats) > 0 {
							db = db.Where(fmt.Sprintf("%s IN (?)", field), floats)
						}
					case Boolean:
						bools := toBoolSlice(vals)
						if len(bools) > 0 {
							db = db.Where(fmt.Sprintf("%s IN (?)", field), bools)
						}
					default:
						db = db.Where(fmt.Sprintf("%s IN (?)", field), vals)
					}
				}

			case "eq":
				vals := collectINValues(group, true) // une repetidos + CSV
				if len(vals) > 1 {
					// tratar como IN
					switch f.Type {
					case Integer:
						ints := toIntSlice(vals)
						if len(ints) > 0 {
							db = db.Where(fmt.Sprintf("%s IN (?)", field), ints)
						}
					case Float, Decimal:
						floats := toFloatSlice(vals)
						if len(floats) > 0 {
							db = db.Where(fmt.Sprintf("%s IN (?)", field), floats)
						}
					case Boolean:
						bools := toBoolSlice(vals)
						if len(bools) > 0 {
							db = db.Where(fmt.Sprintf("%s IN (?)", field), bools)
						}
					default:
						db = db.Where(fmt.Sprintf("%s IN (?)", field), vals)
					}
				} else if len(vals) == 1 {
					db = db.Where(fmt.Sprintf("%s = ?", field), castOne(vals[0], f.Type))
				}

			case "ne":
				v := strings.ToLower(strings.TrimSpace(fmt.Sprint(group[0].Value)))
				if v == "" || v == "null" {
					db = db.Where(fmt.Sprintf("%s IS NOT NULL", field))
				} else {
					db = db.Where(fmt.Sprintf("%s <> ?", field), castOne(group[0].Value, f.Type))
				}

			case "like":
				for _, g := range group {
					val := fmt.Sprintf("%%%v%%", g.Value)
					db = db.Where(fmt.Sprintf("%s ILIKE ?", field), val)
				}

			case "gt", "lt", "gte", "lte":
				for _, g := range group {
					val := castOne(g.Value, f.Type)
					switch op {
					case "gt":
						db = db.Where(fmt.Sprintf("%s > ?", field), val)
					case "lt":
						db = db.Where(fmt.Sprintf("%s < ?", field), val)
					case "gte":
						db = db.Where(fmt.Sprintf("%s >= ?", field), val)
					case "lte":
						db = db.Where(fmt.Sprintf("%s <= ?", field), val)
					}
				}

			case "isnull":
				db = db.Where(fmt.Sprintf("%s IS NULL", field))

			case "notnull":
				db = db.Where(fmt.Sprintf("%s IS NOT NULL", field))

			default:
				// Fallback: trata como EQ por cada filtro
				for _, g := range group {
					db = db.Where(fmt.Sprintf("%s = ?", field), castOne(g.Value, f.Type))
				}
			}
		}
	}

	return db
}

func toIntSlice(in []string) []int {
	out := make([]int, 0, len(in))
	for _, s := range in {
		if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func toFloatSlice(in []string) []float64 {
	out := make([]float64, 0, len(in))
	for _, s := range in {
		if f, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
			out = append(out, f)
		}
	}
	return out
}

func toBoolSlice(in []string) []bool {
	out := make([]bool, 0, len(in))
	for _, s := range in {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "true", "1", "t", "yes", "y", "si", "sí":
			out = append(out, true)
		case "false", "0", "f", "no", "n":
			out = append(out, false)
		}
	}
	return out
}

func sanitizeField(field string) string {
	// Permitir solo letras, números, guiones bajos y puntos (para joins)
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '_' || r == '.' {
			return r
		}
		return -1
	}, field)
}

type RelationalFilter struct {
	Alias        string // alias opcional si necesitás para joins complejos
	ExistsSQL    string
	NotExistsSQL string
}

var relationalFilters = map[string]RelationalFilter{}

func RegisterRelationalFilter(fieldName string, filter RelationalFilter) {
	relationalFilters[fieldName] = filter
}

func ApplyRelationalFilters(db *gorm.DB, filters []FieldSearch) (*gorm.DB, []FieldSearch) {
	var cleanFilters []FieldSearch

	for _, f := range filters {
		rf, ok := relationalFilters[f.Field]
		if !ok {
			cleanFilters = append(cleanFilters, f)
			continue
		}

		boolVal := strings.ToLower(fmt.Sprint(f.Value)) == "true"

		if boolVal {
			db = db.Where(rf.ExistsSQL)
		} else {
			db = db.Where(rf.NotExistsSQL)
		}
	}

	return db, cleanFilters
}

func collectINValues(group []FieldSearch, allowCSV bool) []string {
	vals := make([]string, 0, len(group))
	for _, g := range group {
		switch v := g.Value.(type) {
		case []string:
			for _, t := range v {
				t = strings.TrimSpace(t)
				if t != "" {
					vals = append(vals, t)
				}
			}
		case []any:
			for _, it := range v {
				s := strings.TrimSpace(fmt.Sprint(it))
				if s != "" {
					vals = append(vals, s)
				}
			}
		case string:
			s := strings.TrimSpace(v)
			if s == "" {
				continue
			}
			if allowCSV && strings.Contains(s, ",") {
				for _, t := range strings.Split(s, ",") {
					t = strings.TrimSpace(t)
					if t != "" {
						vals = append(vals, t)
					}
				}
			} else {
				vals = append(vals, s)
			}
		default:
			s := strings.TrimSpace(fmt.Sprint(v))
			if s != "" {
				// ojo: si aquí llega el print de un slice no tipado, ya cae como un valor único;
				// por eso arriba manejamos []string y []any explícitamente.
				vals = append(vals, s)
			}
		}
	}

	// dedup
	if len(vals) > 1 {
		seen := make(map[string]struct{}, len(vals))
		out := vals[:0]
		for _, v := range vals {
			if _, ok := seen[v]; !ok {
				seen[v] = struct{}{}
				out = append(out, v)
			}
		}
		vals = out
	}
	return vals
}

func castOne(v interface{}, ft FieldType) interface{} {
	s := strings.TrimSpace(fmt.Sprint(v))
	switch ft {
	case Integer:
		if n, err := strconv.Atoi(s); err == nil {
			return n
		}
	case Float, Decimal:
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return f
		}
	case Boolean:
		switch strings.ToLower(s) {
		case "true", "1", "t", "yes", "y", "si", "sí":
			return true
		case "false", "0", "f", "no", "n":
			return false
		}
	}
	// String / Date / Time / fallback
	return s
}
