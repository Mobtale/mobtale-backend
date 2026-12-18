package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

func writeVerificationError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	var rejected models.RejectedError
	switch {
	case errors.As(err, &rejected):
		// The reason stays in the server's log; the SDK learns only that it
		// was rejected.
		log.Warn("completion rejected", "engagement_id", rejected.EngagementID, "reason", rejected.Reason, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "FRAUD_DETECTED", "the completion was not accepted", false)
	case errors.Is(err, httpx.ErrInvalidJSON), errors.Is(err, models.ErrMissingDeliveryID), errors.Is(err, models.ErrMissingStartToken),
		errors.Is(err, models.ErrInvalidIdempotencyKey), errors.Is(err, models.ErrInvalidAnswer), errors.Is(err, models.ErrInvalidReversalReason):
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), false)
	case errors.Is(err, models.ErrEngagementNotFound):
		httpx.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", err.Error(), false)
	case errors.Is(err, models.ErrDeliveryInvalid):
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "DELIVERY_INVALID", err.Error(), false)
	case errors.Is(err, models.ErrStartTokenInvalid):
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "START_TOKEN_INVALID", err.Error(), false)
	case errors.Is(err, models.ErrCampaignNotActive):
		httpx.WriteError(w, r, http.StatusConflict, "CAMPAIGN_STATE_CONFLICT", err.Error(), false)
	case errors.Is(err, models.ErrIdempotencyConflict):
		httpx.WriteError(w, r, http.StatusConflict, "IDEMPOTENCY_CONFLICT", err.Error(), false)
	case errors.Is(err, models.ErrDailyCapReached):
		httpx.WriteError(w, r, http.StatusConflict, "DAILY_CAP_REACHED", err.Error(), false)
	case errors.Is(err, models.ErrBudgetExhausted):
		httpx.WriteError(w, r, http.StatusConflict, "BUDGET_EXHAUSTED", err.Error(), false)
	case errors.Is(err, models.ErrEngagementNotVerified):
		httpx.WriteError(w, r, http.StatusConflict, "ENGAGEMENT_NOT_VERIFIED", err.Error(), false)
	case errors.Is(err, models.ErrCreditsSpent):
		httpx.WriteError(w, r, http.StatusConflict, "INSUFFICIENT_CREDITS", err.Error(), false)
	case errors.Is(err, models.ErrReversalNotCovered):
		httpx.WriteError(w, r, http.StatusConflict, "REVERSAL_NOT_COVERED", err.Error(), false)
	default:
		log.Error("engagement request failed", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "unexpected error", false)
	}
}
