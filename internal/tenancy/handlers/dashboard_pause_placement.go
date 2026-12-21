package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// PausePlacement is POST /v1/dashboard/placements/{placementId}/pause.
func (d *Dashboard) PausePlacement(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	placement, err := d.tenancy.SetPublisherPlacementPaused(r.Context(), publisherID, r.PathValue("placementId"), true)
	if err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newPlacementResponse(placement))
}
