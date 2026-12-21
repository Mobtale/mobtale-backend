package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func writeTenancyError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, httpx.ErrInvalidJSON),
		errors.Is(err, models.ErrInvalidName),
		errors.Is(err, models.ErrInvalidPlatform),
		errors.Is(err, models.ErrInvalidEnvironment),
		errors.Is(err, models.ErrInvalidGigTypes),
		errors.Is(err, models.ErrInvalidCategory):
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), false)
	case errors.Is(err, models.ErrPublisherNotFound),
		errors.Is(err, models.ErrBrandNotFound),
		errors.Is(err, models.ErrAppNotFound),
		errors.Is(err, models.ErrPlacementNotFound),
		errors.Is(err, models.ErrCredentialNotFound):
		httpx.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", err.Error(), false)
	case errors.Is(err, models.ErrInvalidSecret):
		httpx.WriteError(w, r, http.StatusUnauthorized, "INVALID_API_SECRET", "API secret is missing, unknown or revoked", false)
	default:
		log.Error("tenancy request failed", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "unexpected error", false)
	}
}
