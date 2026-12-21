package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// IssueCredential is POST /v1/dashboard/apps/{appId}/api-credentials.
func (d *Dashboard) IssueCredential(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	var req struct {
		Environment string `json:"environment"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	issued, err := d.tenancy.IssuePublisherCredential(r.Context(), publisherID, r.PathValue("appId"), req.Environment)
	if err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusCreated, newIssuedCredentialResponse(issued))
}
