// utils/date_range.go
package utils

import (
	"context"
	"time"
)

type DateRange struct {
	Field    string    // p.ej. "register_date"
	StartUTC time.Time // inclusive
	EndUTC   time.Time // exclusive
	HasRange bool
}

type dateRangeKey struct{}

func WithDateRange(ctx context.Context, dr DateRange) context.Context {
	return context.WithValue(ctx, dateRangeKey{}, dr)
}

func DateRangeFrom(ctx context.Context) (DateRange, bool) {
	v := ctx.Value(dateRangeKey{})
	if v == nil {
		return DateRange{}, false
	}
	dr, ok := v.(DateRange)
	return dr, ok && dr.HasRange
}
