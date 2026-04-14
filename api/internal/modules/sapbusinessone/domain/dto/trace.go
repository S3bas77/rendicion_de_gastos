package dto

import "time"

type RequestTrace struct {
	Method      string
	URL         string
	Headers     map[string]string
	RequestBody string
	Response    string
	StatusCode  int
	Duration    time.Duration
	Retries     int
	StartedAt   time.Time
	EndedAt     time.Time
}
