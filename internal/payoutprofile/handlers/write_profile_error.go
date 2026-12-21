package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Errors never echo what was sent: a refused number stays out of the answer
// and the log.
func writeProfileError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, httpx.ErrInvalidJSON), errors.Is(err, models.ErrInvalidAccountHolder), errors.Is(err, models.ErrInvalidAddress), errors.Is(err, models.ErrInvalidAccountNumber),
		errors.Is(err, models.ErrInvalidIFSC), errors.Is(err, models.ErrInvalidPAN), errors.Is(err, models.ErrInvalidGSTIN):
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), false)
	case errors.Is(err, models.ErrNotOwner):
		httpx.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", err.Error(), false)
	case errors.Is(err, models.ErrNotFound):
		httpx.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "no payout details have been added", false)
	case errors.Is(err, models.ErrUnreadable):
		log.Error("payout details unreadable", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusInternalServerError, "PAYOUT_DETAILS_UNREADABLE", "the stored payout details can't be opened with the current key", false)
	default:
		log.Error("payout profile request failed", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "unexpected error", false)
	}
}
