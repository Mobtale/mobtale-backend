package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Audience is GET /v1/dashboard/reports/audience.
func (d *PublisherDashboard) Audience(w http.ResponseWriter, r *http.Request) {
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
	report, err := d.events.PublisherAudience(r.Context(), publisherID, filter)
	if err != nil {
		writeSummariesError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newAudienceResponse(report))
}
