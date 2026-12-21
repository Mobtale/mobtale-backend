package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Earnings is GET /v1/dashboard/reports/earnings.
func (d *PublisherDashboard) Earnings(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	filter, err := summaryFilterFrom(r)
	if err != nil {
		writeSummariesError(w, r, d.log, err)
		return
	}
	report, err := d.events.PublisherEarnings(r.Context(), publisherID, filter)
	if err != nil {
		writeSummariesError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newEarningsResponse(report))
}
