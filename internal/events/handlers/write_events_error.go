package handlers

import (
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Event contents never reach the log: properties are the SDK's to fill.
func writeEventsError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	var limited models.RateLimitedError
	switch {
	case errors.Is(err, httpx.ErrInvalidJSON), errors.Is(err, models.ErrEmptyBatch),
		errors.Is(err, models.ErrBatchTooLarge), errors.Is(err, models.ErrInvalidEvent):
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), false)
	case errors.As(err, &limited):
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(limited.RetryAfter.Seconds()))))
		httpx.WriteError(w, r, http.StatusTooManyRequests, "RATE_LIMITED", err.Error(), true)
	default:
		log.Error("event batch failed", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "unexpected error", false)
	}
}
