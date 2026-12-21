package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// AppCredentials is GET /v1/dashboard/apps/{appId}/api-credentials.
func (d *Dashboard) AppCredentials(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	credentials, err := d.tenancy.PublisherAppCredentials(r.Context(), publisherID, r.PathValue("appId"))
	if err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, listResponse[credentialResponse]{Items: mapEach(credentials, newCredentialResponse)})
}
