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
	case errors.Is(err, models.ErrInvalidCredentials):
		httpx.WriteError(w, r, http.StatusUnauthorized, "INVALID_CREDENTIALS", err.Error(), false)
	case errors.Is(err, models.ErrInvalidInvite):
		httpx.WriteError(w, r, http.StatusUnauthorized, "INVALID_INVITE", err.Error(), false)
	case errors.Is(err, models.ErrForbidden), errors.Is(err, models.ErrNotTeamOwner):
		httpx.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", err.Error(), false)
	case errors.Is(err, models.ErrReadOnly):
		httpx.WriteError(w, r, http.StatusForbidden, "READ_ONLY", err.Error(), false)
	case errors.Is(err, models.ErrEmailTaken):
		httpx.WriteError(w, r, http.StatusConflict, "EMAIL_TAKEN", err.Error(), false)
	case errors.Is(err, models.ErrLastOwner):
		httpx.WriteError(w, r, http.StatusConflict, "LAST_OWNER", err.Error(), false)
	case errors.Is(err, models.ErrNotInvited), errors.Is(err, models.ErrOwnAccount), errors.Is(err, models.ErrNoPassword):
		httpx.WriteError(w, r, http.StatusConflict, "TEAM_STATE_CONFLICT", err.Error(), false)
	case errors.Is(err, models.ErrWrongPassword):
		httpx.WriteError(w, r, http.StatusBadRequest, "WRONG_PASSWORD", err.Error(), false)
	case errors.Is(err, httpx.ErrInvalidJSON),
		errors.Is(err, models.ErrInvalidName),
		errors.Is(err, models.ErrInvalidRole),
		errors.Is(err, models.ErrInvalidScope),
		errors.Is(err, models.ErrInvalidReason),
		errors.Is(err, models.ErrInvalidAuditCursor),
		errors.Is(err, models.ErrInvalidEmail),
		errors.Is(err, models.ErrInvalidPassword),
		errors.Is(err, models.ErrInvalidTeamRole):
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
