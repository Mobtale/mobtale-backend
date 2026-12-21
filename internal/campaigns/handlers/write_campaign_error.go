package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func writeCampaignError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, httpx.ErrInvalidJSON),
		errors.Is(err, models.ErrInvalidName),
		errors.Is(err, models.ErrInvalidGigType),
		errors.Is(err, models.ErrInvalidPricing),
		errors.Is(err, models.ErrInvalidSchedule),
		errors.Is(err, models.ErrInvalidPlacements),
		errors.Is(err, models.ErrInvalidCreative),
		errors.Is(err, models.ErrInvalidPoll),
		errors.Is(err, models.ErrInvalidFunding),
		errors.Is(err, models.ErrInvalidDailyBudget),
		errors.Is(err, models.ErrPlacementGigType),
		errors.Is(err, models.ErrInvalidListFilter), errors.Is(err, models.ErrInvalidLimit),
		errors.Is(err, models.ErrInvalidPhase):
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), false)
	case errors.Is(err, models.ErrBrandNotFound),
		errors.Is(err, models.ErrPlacementNotFound),
		errors.Is(err, models.ErrCampaignNotFound):
		httpx.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", err.Error(), false)
	case errors.Is(err, models.ErrStatusConflict):
		httpx.WriteError(w, r, http.StatusConflict, "CAMPAIGN_STATE_CONFLICT", err.Error(), false)
	case errors.Is(err, models.ErrBudgetTooLow):
		httpx.WriteError(w, r, http.StatusConflict, "BUDGET_EXHAUSTED", err.Error(), false)
	case errors.Is(err, models.ErrFundingKeyReused):
		httpx.WriteError(w, r, http.StatusConflict, "IDEMPOTENCY_CONFLICT", err.Error(), false)
	default:
		log.Error("campaign request failed", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "unexpected error", false)
	}
}
