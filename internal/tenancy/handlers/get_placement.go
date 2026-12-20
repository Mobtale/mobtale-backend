package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// GetPlacement is GET /v1/admin/placements/{placementId}.
func (a *Admin) GetPlacement(w http.ResponseWriter, r *http.Request) {
	found, err := a.tenancy.GetPlacement(r.Context(), r.PathValue("placementId"))
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newPlacementResponse(found))
}
