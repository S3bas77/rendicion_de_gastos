package utils

import "context"

type contextKey string

const TraceIDKey contextKey = "trace_id"
const TraceUserKey contextKey = "trace_user_id"

func SetTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, TraceIDKey, traceID)
}

func SetTraceUserId(ctx context.Context, traceUser string) context.Context {
	return context.WithValue(ctx, TraceUserKey, traceUser)
}

func GetTraceID(ctx context.Context) string {
	v := ctx.Value(TraceIDKey)
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
func GetTraceUserId(ctx context.Context) string {
	v := ctx.Value(TraceUserKey)
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}