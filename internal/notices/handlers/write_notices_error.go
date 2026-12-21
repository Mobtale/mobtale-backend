package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func writeNoticesError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, httpx.ErrInvalidJSON), errors.Is(err, models.ErrInvalidAnnouncement), errors.Is(err, models.ErrInvalidCursor):
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), false)
	default:
		log.Error("notices request failed", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "unexpected error", false)
	}
}
