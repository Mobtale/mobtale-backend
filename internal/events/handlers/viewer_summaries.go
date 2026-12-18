package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// viewerSummaries reads the filter and the caller's scope and returns the
// rows the caller may see. It writes the error and reports false when it
// cannot.
func (h *Dashboard) viewerSummaries(w http.ResponseWriter, r *http.Request) (models.SummaryFilter, []models.DailySummary, bool) {
	viewer, ok := h.viewerFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "this caller has no report scope", false)
		return models.SummaryFilter{}, nil, false
	}
	filter, err := summaryFilterFrom(r)
	if err != nil {
		writeSummariesError(w, r, h.log, err)
		return models.SummaryFilter{}, nil, false
	}
	scoped, summaries, err := h.events.ViewerSummaries(r.Context(), viewer, filter)
	if err != nil {
		writeSummariesError(w, r, h.log, err)
		return models.SummaryFilter{}, nil, false
	}
	return scoped, summaries, true
}
