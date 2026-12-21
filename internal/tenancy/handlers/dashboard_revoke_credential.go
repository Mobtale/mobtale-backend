package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// RevokeCredential is POST /v1/dashboard/api-credentials/{credentialId}/revoke.
func (d *Dashboard) RevokeCredential(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	credential, err := d.tenancy.RevokePublisherCredential(r.Context(), publisherID, r.PathValue("credentialId"))
	if err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newCredentialResponse(credential))
}
