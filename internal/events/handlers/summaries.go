package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Summaries is GET /v1/admin/reports/events.
func (h *Reports) Summaries(w http.ResponseWriter, r *http.Request) {
	filter, err := summaryFilterFrom(r)
	if err != nil {
		writeSummariesError(w, r, h.log, err)
		return
	}
	summaries, err := h.events.DailySummaries(r.Context(), filter)
	if err != nil {
		writeSummariesError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newEventSummariesResponse(filter, summaries))
}
