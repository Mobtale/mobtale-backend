package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Engagements is GET /v1/dashboard/engagements.
func (d *PublisherDashboard) Engagements(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	filter, err := transactionFilterFrom(r, publisherID)
	if err != nil {
		writeSummariesError(w, r, d.log, err)
		return
	}
	page, err := d.events.PublisherEngagements(r.Context(), filter)
	if err != nil {
		writeSummariesError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newPageBody(page.Items, page.NextCursor, newEngagementBody))
}
