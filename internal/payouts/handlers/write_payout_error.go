package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func writePayoutError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, httpx.ErrInvalidJSON), errors.Is(err, models.ErrInvalidAmount), errors.Is(err, models.ErrInvalidPayoutRef), errors.Is(err, models.ErrInvalidCursor):
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), false)
	case errors.Is(err, models.ErrPublisherNotFound):
		httpx.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", err.Error(), false)
	case errors.Is(err, models.ErrExceedsPayable):
		httpx.WriteError(w, r, http.StatusConflict, "PAYOUT_EXCEEDS_PAYABLE", err.Error(), false)
	case errors.Is(err, models.ErrPayoutRefReused):
		httpx.WriteError(w, r, http.StatusConflict, "IDEMPOTENCY_CONFLICT", err.Error(), false)
	default:
		log.Error("payout request failed", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "unexpected error", false)
	}
}
