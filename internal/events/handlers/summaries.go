package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (h *Reports) Summaries(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	from, fromErr := time.Parse(summaryDateLayout, query.Get("from"))
	to, toErr := time.Parse(summaryDateLayout, query.Get("to"))
	if fromErr != nil || toErr != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", models.ErrInvalidSummaryRange.Error(), false)
		return
	}
	filter := models.SummaryFilter{
		From: from, To: to,
		PublisherID: query.Get("publisherId"), AppID: query.Get("appId"),
		CampaignID: query.Get("campaignId"), Environment: query.Get("environment"),
	}
	summaries, err := h.events.DailySummaries(r.Context(), filter)
	switch {
	case errors.Is(err, models.ErrInvalidSummaryRange), errors.Is(err, models.ErrSummaryRangeTooLong), errors.Is(err, models.ErrInvalidEnvironment):
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), false)
	case err != nil:
		h.log.Error("event summaries failed", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "unexpected error", false)
	default:
		httpx.WriteJSON(w, http.StatusOK, newEventSummariesResponse(filter, summaries))
	}
}
