package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type EvoRange string

const (
	Evo1M   EvoRange = "1M"
	Evo3M   EvoRange = "3M"
	Evo6M   EvoRange = "6M"
	EvoAnio EvoRange = "YEAR"
)

type EvolutionQuery struct {
	Range            EvoRange
	TZ               string
	ActionEvent      string
	UsuarioID        *uint
	BusinessUnitID   *int
	ClientID         *int
	ProjectID        *int
	GroupID          *int
	ExcludeReembolso bool
	Status           string // default "A"
}

type EvolutionPoint struct {
	BucketStart time.Time
	Total       float64
}

type EvolutionRepo interface {
	Aggregate(ctx context.Context, tzName, trunc string, start, end time.Time, f EvolutionFilters) ([]EvolutionPoint, error)
}

type EvolutionFilters struct {
	UsuarioID        *uint
	BusinessUnitID   *int
	ClientID         *int
	ProjectID        *int
	GroupID          *int
	ExcludeReembolso bool
	Status           string
}

type EvolutionResponse struct {
	Range  string    `json:"range"`
	Labels []string  `json:"labels"`
	Values []float64 `json:"values"`
}

type EvolutionService struct {
	repo EvolutionRepo
}

func endOfMonthInclusive(t time.Time) time.Time {
	y, m, _ := t.Date()
	loc := t.Location()
	// primer día del próximo mes menos 1ns => último instante del mes actual
	return time.Date(y, m+1, 1, 0, 0, 0, 0, loc).Add(-time.Nanosecond)
}

func NewEvolutionService(repo EvolutionRepo) *EvolutionService {
	return &EvolutionService{repo: repo}
}

type rangePlan struct {
	Start    time.Time
	End      time.Time
	Trunc    string // "day"|"week"|"month"
	Buckets  int
	LabelFor func(idx int, start time.Time) string
}

var esShortMonths = []string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"}

func normalizeRange(r string) EvoRange {
	switch strings.ToUpper(strings.TrimSpace(r)) {
	case string(Evo1M):
		return Evo1M
	case string(Evo3M):
		return Evo3M
	case string(Evo6M):
		return Evo6M
	default:
		return EvoAnio
	}
}

func validateTZ(tz string) string {
	if strings.TrimSpace(tz) == "" {
		return "America/La_Paz"
	}
	return tz
}

func truncateToDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}
func firstDayOfMonth(t time.Time) time.Time {
	y, m, _ := t.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, t.Location())
}

func (s *EvolutionService) plan(now time.Time, r EvoRange, tz *time.Location) rangePlan {
	switch r {
	case Evo1M:
		start := truncateToDay(now.In(tz)).AddDate(0, 0, -29)
		return rangePlan{
			Start:   start,
			End:     truncateToDay(now.In(tz)).Add(24 * time.Hour), // exclusivo (ok)
			Trunc:   "day",
			Buckets: 30,
			LabelFor: func(i int, _ time.Time) string {
				d := start.AddDate(0, 0, i)
				return d.Format("02 Jan")
			},
		}
	case Evo3M:
		today := truncateToDay(now.In(tz))
		startOfWeek := today.AddDate(0, 0, -int((int(today.Weekday())+6)%7)) // lunes
		start := startOfWeek.AddDate(0, 0, -(11 * 7))
		return rangePlan{
			Start:   start,
			End:     start.AddDate(0, 0, 12*7), // exclusivo (ok)
			Trunc:   "week",
			Buckets: 12,
			LabelFor: func(i int, _ time.Time) string {
				return "S" + strconvItoa(i+1)
			},
		}
	case Evo6M, EvoAnio:
		months := 12
		if r == Evo6M {
			months = 6
		}
		nowTZ := now.In(tz)
		start := firstDayOfMonth(nowTZ).AddDate(0, -(months - 1), 0)
		end := endOfMonthInclusive(firstDayOfMonth(nowTZ)) // <-- último día del mes actual (INCLUSIVO)
		return rangePlan{
			Start:   start,
			End:     end,
			Trunc:   "month",
			Buckets: months,
			LabelFor: func(i int, _ time.Time) string {
				d := start.AddDate(0, i, 0)
				return esShortMonths[int(d.Month())-1]
			},
		}
	default:
		return s.plan(now, EvoAnio, tz)
	}
}

func toEsDayShort(s string) string {
	// espera "02 Jan", convierte a "02 oct"
	parts := strings.SplitN(s, " ", 2)
	if len(parts) != 2 {
		return s
	}
	m := strings.ToLower(parts[1])
	mapEnEs := map[string]string{
		"jan": "ene", "feb": "feb", "mar": "mar", "apr": "abr", "may": "may", "jun": "jun",
		"jul": "jul", "aug": "ago", "sep": "sep", "oct": "oct", "nov": "nov", "dec": "dic",
	}
	if es, ok := mapEnEs[m]; ok {
		return parts[0] + " " + es
	}
	return s
}

func strconvItoa(v int) string {
	// tiny alloc-less itoa
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

func (s *EvolutionService) GetEvolution(ctx context.Context, q EvolutionQuery) (EvolutionResponse, error) {
	tzName := validateTZ(q.TZ)
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		loc = time.FixedZone("BOT", -4*60*60)
	}
	now := time.Now().In(loc)
	r := normalizeRange(string(q.Range))
	p := s.plan(now, r, loc)

	rows, err := s.repo.Aggregate(ctx, tzName, p.Trunc, p.Start, p.End, EvolutionFilters{
		UsuarioID:        q.UsuarioID,
		BusinessUnitID:   q.BusinessUnitID,
		ClientID:         q.ClientID,
		ProjectID:        q.ProjectID,
		GroupID:          q.GroupID,
		ExcludeReembolso: q.ExcludeReembolso,
		Status:           q.Status,
	})
	if err != nil {
		return EvolutionResponse{}, err
	}

	// materializar buckets
	labels := make([]string, p.Buckets)
	values := make([]float64, p.Buckets)

	keyFor := func(trunc string, t time.Time, loc *time.Location) string {
		switch trunc {
		case "day":
			y, m, d := t.Date()
			return fmt.Sprintf("%04d-%02d-%02d", y, int(m), d)
		case "week":
			y, w := t.ISOWeek()
			return fmt.Sprintf("%04d-W%02d", y, w)
		default: // "month"
			y, m, _ := t.Date()
			return fmt.Sprintf("%04d-%02d", y, int(m))
		}
	}

	index := map[string]float64{}

	for _, r := range rows {
		k := keyFor(p.Trunc, r.BucketStart, loc)
		index[k] += r.Total
		fmt.Printf("[Service] row key=%s bucket_start=%s total=%.2f\n",
			k, r.BucketStart.In(loc).Format(time.RFC3339), r.Total)
	}

	cursor := p.Start.In(loc)
	for i := 0; i < p.Buckets; i++ {
		lbl := p.LabelFor(i, p.Start)
		if p.Trunc == "day" {
			lbl = toEsDayShort(lbl)
		}
		labels[i] = lbl

		k := keyFor(p.Trunc, cursor, loc)
		if v, ok := index[k]; ok {
			values[i] = v
		} else {
			values[i] = 0
		}

		fmt.Printf("[Service] cursor key=%s cursor=%s value=%.2f\n",
			k, cursor.Format(time.RFC3339), values[i])

		switch p.Trunc {
		case "day":
			cursor = cursor.AddDate(0, 0, 1)
		case "week":
			cursor = cursor.AddDate(0, 0, 7)
		default: // month
			cursor = cursor.AddDate(0, 1, 0)
		}
	}

	return EvolutionResponse{
		Range:  string(r),
		Labels: labels,
		Values: values,
	}, nil
}
