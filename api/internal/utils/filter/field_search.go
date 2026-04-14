package filter

import (
	"net/http"
	"strconv"
	"strings"
)

type FieldType string

const (
	String  FieldType = "string"
	Integer FieldType = "int"
	Float   FieldType = "float"
	Date    FieldType = "date"
	Time    FieldType = "time"
	Boolean FieldType = "bool"
	Decimal FieldType = "decimal"
)

// Operadores
const (
	OpEQ   = "eq"   // =
	OpLIKE = "like" // LIKE / ILIKE
	OpGTE  = "gte"  // >=
	OpLTE  = "lte"  // <=
	OpGT   = "gt"   // >
	OpLT   = "lt"   // <
	OpIN   = "in"   // IN (...)
)

type FieldSearch struct {
	Field    string      // nombre del campo en la tabla
	Value    interface{} // valor del filtro (string o []string según el caso)
	Type     FieldType   // tipo de dato del campo
	Operator string      // eq, like, gte, lte, gt, lt, in
}

type Pagination struct {
	Page     int
	PageSize int
	SortBy   string
	SortDesc bool
}

const (
	defaultPage     = 1
	defaultPageSize = 10
	maxPageSize     = 2000
	maxPage         = 1_000_000
)

// Offset para usar en SQL
func (p Pagination) Offset() int {
	if p.Page < 1 {
		return 0
	}
	return (p.Page - 1) * p.PageSize
}

// NewPaginationFromRequest lee page, page_size/pageSize, sortBy, sortDesc (o order=desc)
// y aplica defaults/limitaciones. Valida sortBy contra fieldMap si se provee.
func NewPaginationFromRequest(r *http.Request, defaultSortBy string, allowedSortFields ...map[string]FieldType) Pagination {
	q := r.URL.Query()

	p := Pagination{
		Page:     defaultPage,
		PageSize: defaultPageSize,
		SortBy:   defaultSortBy,
		SortDesc: true, // descendente por defecto
	}

	// page
	if v := q.Get("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= maxPage {
			p.Page = n
		}
	}

	// page_size (snake) o pageSize (camel)
	if v := firstNonEmpty(q.Get("page_size"), q.Get("pageSize")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			if n > maxPageSize {
				n = maxPageSize
			}
			p.PageSize = n
		}
	}

	// sortBy
	if v := q.Get("sortBy"); v != "" {
		p.SortBy = v
	}
	if len(allowedSortFields) > 0 && len(allowedSortFields[0]) > 0 {
		if _, ok := allowedSortFields[0][p.SortBy]; !ok {
			p.SortBy = defaultSortBy
		}
	}

	// sortDesc=true/1 o order=desc/asc
	if v := strings.TrimSpace(q.Get("sortDesc")); v != "" {
		p.SortDesc = v == "true" || v == "1"
	} else {
		if strings.EqualFold(q.Get("order"), "desc") {
			p.SortDesc = true
		} else if strings.EqualFold(q.Get("order"), "asc") {
			p.SortDesc = false
		}
	}

	return p
}

// ParseFiltersFromRequestExtra
// - Soporta: ?campo=val1,val2  y  ?campo=val1&campo=val2
// - Si se usa ?campo__in=... fuerza operador IN
// - Si no se especifica op y hay múltiples tokens -> IN; si hay uno -> EQ
// - Para operadores distintos de eq/in (like, gte, lte, gt, lt), cada token genera un filtro separado.
func ParseFiltersFromRequestExtra(r *http.Request, fieldMap map[string]FieldType) []FieldSearch {
	q := r.URL.Query()

	// Agrupa tokens por (campo, operador)
	type key struct{ field, op string }
	bucket := make(map[key][]string)

	for rawKey, values := range q {
		parts := strings.SplitN(rawKey, "__", 2)
		fieldName := parts[0]
		op := OpEQ
		if len(parts) == 2 && parts[1] != "" {
			op = strings.ToLower(parts[1])
		}
		// Solo campos permitidos
		if _, ok := fieldMap[fieldName]; !ok {
			continue
		}

		// Recolecta tokens: repetidos + CSV
		for _, v := range values {
			for _, t := range strings.Split(v, ",") {
				t = strings.TrimSpace(t)
				if t != "" {
					k := key{field: fieldName, op: op}
					bucket[k] = append(bucket[k], t)
				}
			}
		}
	}

	// Construye filtros finales
	var filters []FieldSearch
	for k, tokens := range bucket {
		ft := fieldMap[k.field]
		tokens = unique(tokens)
		if len(tokens) == 0 {
			continue
		}

		switch strings.ToLower(k.op) {
		case OpIN:
			// Forzado IN
			filters = append(filters, FieldSearch{
				Field:    k.field,
				Value:    tokens, // []string (el repo castea al tipo real)
				Type:     ft,
				Operator: OpIN,
			})
		case "", OpEQ:
			if len(tokens) == 1 {
				filters = append(filters, FieldSearch{
					Field:    k.field,
					Value:    tokens[0],
					Type:     ft,
					Operator: OpEQ,
				})
			} else {
				filters = append(filters, FieldSearch{
					Field:    k.field,
					Value:    tokens, // []string -> IN implícito
					Type:     ft,
					Operator: OpIN,
				})
			}
		default:
			// Para like/gte/lte/gt/lt: un filtro por token
			for _, t := range tokens {
				filters = append(filters, FieldSearch{
					Field:    k.field,
					Value:    t,
					Type:     ft,
					Operator: k.op,
				})
			}
		}
	}

	return filters
}

// HasField: útil para flags como has_disbursements=true (se mantiene igual)
func HasField(filters []FieldSearch, name string, value interface{}) bool {
	for _, v := range filters {
		if v.Field == name && v.Value == value {
			return true
		}
	}
	return false
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func unique(in []string) []string {
	if len(in) < 2 {
		return in
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	return out
}
