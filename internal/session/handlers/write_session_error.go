package handlers

import (
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

func writeSessionError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	var limited models.RateLimitedError
	switch {
	case errors.Is(err, httpx.ErrInvalidJSON), errors.Is(err, models.ErrInvalidPartnerUserRef):
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), false)
	case errors.As(err, &limited):
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(limited.RetryAfter.Seconds()))))
		httpx.WriteError(w, r, http.StatusTooManyRequests, "RATE_LIMITED", err.Error(), true)
	case errors.Is(err, models.ErrInvalidSession):
		// Retryable: the SDK asks the host app for a fresh session and tries again.
		httpx.WriteError(w, r, http.StatusUnauthorized, "SESSION_EXPIRED", "session token is missing, unknown or expired", true)
	default:
		log.Error("session request failed", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "unexpected error", false)
	}
}
