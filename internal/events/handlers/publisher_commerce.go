package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Commerce is GET /v1/dashboard/reports/commerce.
func (d *PublisherDashboard) Commerce(w http.ResponseWriter, r *http.Request) {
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
	report, err := d.events.PublisherCommerce(r.Context(), publisherID, filter)
	if err != nil {
		writeSummariesError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newCommerceResponse(report))
}
