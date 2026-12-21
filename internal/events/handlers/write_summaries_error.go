package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func writeSummariesError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, models.ErrInvalidSummaryRange), errors.Is(err, models.ErrSummaryRangeTooLong), errors.Is(err, models.ErrInvalidEnvironment),
		errors.Is(err, models.ErrInvalidTransactionFilter):
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), false)
	default:
		log.Error("event summaries failed", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "unexpected error", false)
	}
}
