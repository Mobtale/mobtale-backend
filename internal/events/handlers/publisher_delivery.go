package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Delivery is GET /v1/dashboard/reports/delivery.
func (d *PublisherDashboard) Delivery(w http.ResponseWriter, r *http.Request) {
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
	report, err := d.events.PublisherDelivery(r.Context(), publisherID, filter)
	if err != nil {
		writeSummariesError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newDeliveryResponse(report))
}
