package logging

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"go.opentelemetry.io/otel/trace"

	"github.com/5pirit5eal/swim-gen/bff/internal/auth"
)

// RequestLogger writes one structured entry per completed request, including the
// trace correlation fields and the authenticated user, and skips /health.
func RequestLogger(logger *slog.Logger, projectID string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)

		attrs := []slog.Attr{
			slog.Group("httpRequest",
				slog.String("method", r.Method),
				slog.String("path", r.URL.RequestURI()),
			),
			slog.Group("httpResponse",
				slog.Int("status", recorder.status),
				slog.Int64("elapsed", time.Since(start).Milliseconds()),
			),
		}

		if traceID := TraceIDFromRequest(r); traceID != "" {
			attrs = append(attrs, slog.String("traceId", traceID))
			if projectID != "" {
				attrs = append(attrs, slog.String(
					"logging.googleapis.com/trace",
					"projects/"+projectID+"/traces/"+traceID,
				))
			}
		}

		// Only log the user on successful responses to avoid inflating MAU counts
		// with requests that carry a spoofed or expired token.
		if recorder.status < http.StatusBadRequest {
			if subject := auth.SubjectFromRequest(r); subject != "" {
				attrs = append(attrs, slog.String("user_id", subject))
			}
		}

		logger.LogAttrs(
			r.Context(),
			levelForStatus(recorder.status),
			r.Method+" "+r.URL.RequestURI()+" "+strconv.Itoa(recorder.status),
			attrs...,
		)
	})
}

// TraceIDFromRequest returns the W3C trace ID of the active span, if any.
func TraceIDFromRequest(r *http.Request) string {
	spanContext := trace.SpanContextFromContext(r.Context())
	if !spanContext.HasTraceID() {
		return ""
	}
	return spanContext.TraceID().String()
}

func levelForStatus(status int) slog.Level {
	switch {
	case status >= http.StatusInternalServerError:
		return slog.LevelError
	case status >= http.StatusBadRequest:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}

// statusRecorder records the status code of the wrapped response writer and keeps
// the streaming interfaces intact.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(body []byte) (int, error) {
	return r.ResponseWriter.Write(body)
}

func (r *statusRecorder) Flush() {
	if flusher, ok := r.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
