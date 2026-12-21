package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Integration is GET /v1/dashboard/integration.
func (d *PublisherDashboard) Integration(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	statuses, err := d.events.IntegrationStatuses(r.Context(), publisherID, time.Now())
	if err != nil {
		writeSummariesError(w, r, d.log, err)
		return
	}
	items := make([]integrationStatusBody, 0, len(statuses))
	for _, s := range statuses {
		items = append(items, newIntegrationStatusBody(s))
	}
	httpx.WriteJSON(w, http.StatusOK, integrationResponse{RecentWindowSeconds: int64(d.events.RecentWindow() / time.Second), Items: items})
}
