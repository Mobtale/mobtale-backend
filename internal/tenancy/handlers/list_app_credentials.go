package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// ListAppCredentials is GET /v1/admin/apps/{appId}/api-credentials. Secrets are never returned.
func (a *Admin) ListAppCredentials(w http.ResponseWriter, r *http.Request) {
	credentials, err := a.tenancy.ListAppCredentials(r.Context(), r.PathValue("appId"))
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, listResponse[credentialResponse]{Items: mapEach(credentials, newCredentialResponse)})
}
