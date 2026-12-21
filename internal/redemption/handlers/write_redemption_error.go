package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

func writeRedemptionError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, httpx.ErrInvalidJSON), errors.Is(err, models.ErrInvalidOrderRef), errors.Is(err, models.ErrInvalidAmount),
		errors.Is(err, models.ErrInvalidPartnerUserRef), errors.Is(err, models.ErrInvalidOrderTotal):
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), false)
	case errors.Is(err, models.ErrNotFound):
		httpx.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", err.Error(), false)
	case errors.Is(err, models.ErrInsufficientCredits):
		httpx.WriteError(w, r, http.StatusConflict, "INSUFFICIENT_CREDITS", err.Error(), false)
	case errors.Is(err, models.ErrNotReserved):
		httpx.WriteError(w, r, http.StatusConflict, "REDEMPTION_NOT_RESERVED", err.Error(), false)
	case errors.Is(err, models.ErrIdempotencyConflict):
		httpx.WriteError(w, r, http.StatusConflict, "IDEMPOTENCY_CONFLICT", err.Error(), false)
	default:
		log.Error("redemption request failed", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "unexpected error", false)
	}
}
