package httpx

import (
	"log/slog"
	"net/http"
)

func WithRecover(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				log.Error("panic", "error", v, "request_id", RequestIDFrom(r.Context()))
				WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "internal error", true)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
