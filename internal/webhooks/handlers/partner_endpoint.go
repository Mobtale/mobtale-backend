package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Endpoint is GET /v1/partner/webhook-endpoint: where the partner's webhooks
// go for its secret's environment.
func (p *Partner) Endpoint(w http.ResponseWriter, r *http.Request) {
	owner, ok := p.ownerFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusUnauthorized, "INVALID_API_SECRET", "API secret is missing, unknown or revoked", false)
		return
	}
	endpoint, found, err := p.webhooks.ActiveEndpoint(r.Context(), owner.PublisherID, owner.Environment)
	if err != nil {
		writeWebhookError(w, r, p.log, err)
		return
	}
	if !found {
		httpx.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "no webhook endpoint is set for this environment", false)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newEndpointResponse(endpoint))
}
