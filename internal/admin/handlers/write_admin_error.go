package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func writeAdminError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, models.ErrInvalidToken):
		httpx.WriteError(w, r, http.StatusUnauthorized, "INVALID_ADMIN_TOKEN", err.Error(), false)
	case errors.Is(err, models.ErrForbidden):
		httpx.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", err.Error(), false)
	case errors.Is(err, httpx.ErrInvalidJSON),
		errors.Is(err, models.ErrInvalidName),
		errors.Is(err, models.ErrInvalidRole),
		errors.Is(err, models.ErrInvalidScope),
		errors.Is(err, models.ErrInvalidReason),
		errors.Is(err, models.ErrInvalidAuditCursor):
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), false)
	case errors.Is(err, models.ErrBrandNotFound),
		errors.Is(err, models.ErrPublisherNotFound),
		errors.Is(err, models.ErrUserNotFound):
		httpx.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", err.Error(), false)
	default:
		log.Error("admin request failed", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "unexpected error", false)
	}
}
