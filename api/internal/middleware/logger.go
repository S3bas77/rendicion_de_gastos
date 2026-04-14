package middleware

import (
	"GoTest/internal/logger"
	"GoTest/internal/utils"
	"bytes"

	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	//"go.uber.org/zap"
)

// responseRecorder envuelve el ResponseWriter para capturar el body y el status
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
	body       *bytes.Buffer
}

func newResponseRecorder(w http.ResponseWriter) *responseRecorder {
	return &responseRecorder{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
		body:           &bytes.Buffer{},
	}
}

func (rr *responseRecorder) WriteHeader(code int) {
	rr.statusCode = code
	rr.ResponseWriter.WriteHeader(code)
}

func (rr *responseRecorder) Write(b []byte) (int, error) {
	rr.body.Write(b) // capturamos el body
	return rr.ResponseWriter.Write(b)
}

// LoggingMiddleware imprime request y response
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// capturar request body
		var reqBody bytes.Buffer
		if r.Body != nil {
			tee := io.TeeReader(r.Body, &reqBody)
			bodyBytes, _ := io.ReadAll(tee)
			r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes)) // reinyectar body para que el handler lo use
		}

		// envolver response
		rec := newResponseRecorder(w)

		// ejecutar handler
		next.ServeHTTP(rec, r)
		traceID := utils.GetTraceID(r.Context())
		if traceID == "" {
			traceID = r.Header.Get(TraceHeader)
		}

		
		fields := logrus.Fields{
			"traceId":     traceID,
			"method":      r.Method,
			"url":         r.URL.String(),
			"remote":      r.RemoteAddr,
			"status":      rec.statusCode,
			"duration_ms": time.Since(start).Milliseconds(),
		}

		entry := logger.Log.WithFields(fields)

		if rec.statusCode >= 400 {
			const maxLogSize = 500

			reqStr := reqBody.String()
			if len(reqStr) > maxLogSize {
				reqStr = reqStr[:maxLogSize] + "...(truncated)"
			}

			respStr := rec.body.String()
			if len(respStr) > maxLogSize {
				respStr = respStr[:maxLogSize] + "...(truncated)"
			}

			fields["request_body"] = reqStr
			fields["response_body"] = respStr

			entry.WithFields(fields).Error("HTTP Request/Response")
			return
		}
		entry.Info("HTTP Request/Response")
	})
}

const TraceHeader = "x-trace-id"
const TraceHeaderUser = "x-user-id"

func TraceMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := r.Header.Get(TraceHeader)
		traceUserId := r.Header.Get(TraceHeaderUser)

		if traceUserId == "" {
			traceUserId = "system"
		}
		if traceID == "" {
			traceID = uuid.NewString()
		}

		ctx := utils.SetTraceID(r.Context(), traceID)
		ctx = utils.SetTraceUserId(r.Context(), traceUserId)
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}
