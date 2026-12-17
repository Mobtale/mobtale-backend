package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// SetEndpoint is POST /v1/admin/publishers/{publisherId}/webhook-endpoints.
func (a *Admin) SetEndpoint(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Environment string `json:"environment"`
		URL         string `json:"url"`
	}
	if err := httpx.DecodeJSON(w, r, a.maxBodyBytes, &req); err != nil {
		writeWebhookError(w, r, a.log, err)
		return
	}
	created, err := a.webhooks.SetEndpoint(r.Context(), r.PathValue("publisherId"), req.Environment, req.URL, time.Now())
	if err != nil {
		writeWebhookError(w, r, a.log, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusCreated, newCreatedEndpointResponse(created))
}
