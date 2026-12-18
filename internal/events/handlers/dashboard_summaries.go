package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Summaries is GET /v1/dashboard/reports/events.
func (h *Dashboard) Summaries(w http.ResponseWriter, r *http.Request) {
	filter, summaries, ok := h.viewerSummaries(w, r)
	if !ok {
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newEventSummariesResponse(filter, summaries))
}
