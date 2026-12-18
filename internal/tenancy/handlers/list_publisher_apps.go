package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// ListPublisherApps is GET /v1/admin/publishers/{publisherId}/apps.
func (a *Admin) ListPublisherApps(w http.ResponseWriter, r *http.Request) {
	apps, err := a.tenancy.ListPublisherApps(r.Context(), r.PathValue("publisherId"))
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, listResponse[appResponse]{Items: mapEach(apps, newAppResponse)})
}
