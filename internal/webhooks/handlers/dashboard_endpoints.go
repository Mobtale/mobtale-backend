package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Endpoints is GET /v1/dashboard/webhook-endpoints.
func (d *Dashboard) Endpoints(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	endpoints, err := d.webhooks.ActiveEndpoints(r.Context(), publisherID)
	if err != nil {
		writeWebhookError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newEndpointListResponse(endpoints))
}
