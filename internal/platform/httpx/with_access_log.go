package httpx

import (
	"log/slog"
	"net/http"
	"time"
)

// Never logs bodies or query strings, so no personal data reaches the logs.
func WithAccessLog(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		log.Info("http",
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", RequestIDFrom(r.Context()),
			"sdk_version", r.Header.Get("X-SDK-Version"),
			"platform", r.Header.Get("X-Platform"),
		)
	})
}
