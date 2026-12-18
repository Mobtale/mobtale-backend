package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Performance is GET /v1/dashboard/reports/performance.
func (h *Dashboard) Performance(w http.ResponseWriter, r *http.Request) {
	viewer, ok := h.viewerFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "this caller has no report scope", false)
		return
	}
	filter, err := summaryFilterFrom(r)
	if err != nil {
		writeSummariesError(w, r, h.log, err)
		return
	}
	report, err := h.events.ViewerPerformance(r.Context(), viewer, filter)
	if err != nil {
		writeSummariesError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newPerformanceResponse(report))
}
