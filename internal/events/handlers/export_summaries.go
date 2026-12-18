package handlers

import (
	"fmt"
	"net/http"
)

// ExportSummaries is GET /v1/dashboard/reports/events/export: the same rows
// as Summaries, as a CSV file.
func (h *Dashboard) ExportSummaries(w http.ResponseWriter, r *http.Request) {
	filter, summaries, ok := h.viewerSummaries(w, r)
	if !ok {
		return
	}
	name := fmt.Sprintf("events-%s-%s.csv", filter.From.Format(summaryDateLayout), filter.To.Format(summaryDateLayout))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.WriteHeader(http.StatusOK)
	if err := writeSummariesCSV(w, summaries); err != nil {
		h.log.Warn("event summaries export cut short", "error", err)
	}
}
