package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// SetEndpoint is PUT /v1/dashboard/webhook-endpoints/{environment}. It
// replaces the endpoint for that environment and returns the new signing
// secret once.
func (d *Dashboard) SetEndpoint(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeWebhookError(w, r, d.log, err)
		return
	}
	created, err := d.webhooks.SetEndpoint(r.Context(), publisherID, r.PathValue("environment"), req.URL, time.Now())
	if err != nil {
		writeWebhookError(w, r, d.log, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, newCreatedEndpointResponse(created))
}
