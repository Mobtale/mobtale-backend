package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// SetEndpoint is PUT /v1/partner/webhook-endpoint. It replaces the endpoint
// for the secret's environment and returns the new signing secret once.
func (p *Partner) SetEndpoint(w http.ResponseWriter, r *http.Request) {
	owner, ok := p.ownerFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusUnauthorized, "INVALID_API_SECRET", "API secret is missing, unknown or revoked", false)
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if err := httpx.DecodeJSON(w, r, p.maxBodyBytes, &req); err != nil {
		writeWebhookError(w, r, p.log, err)
		return
	}
	created, err := p.webhooks.SetEndpoint(r.Context(), owner.PublisherID, owner.Environment, req.URL, time.Now())
	if err != nil {
		writeWebhookError(w, r, p.log, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, newCreatedEndpointResponse(created))
}
