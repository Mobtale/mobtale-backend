package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// ListAppPlacements is GET /v1/admin/apps/{appId}/placements.
func (a *Admin) ListAppPlacements(w http.ResponseWriter, r *http.Request) {
	placements, err := a.tenancy.ListAppPlacements(r.Context(), r.PathValue("appId"))
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, listResponse[placementResponse]{Items: mapEach(placements, newPlacementResponse)})
}
