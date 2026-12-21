package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// ResumePlacement is POST /v1/dashboard/placements/{placementId}/resume.
func (d *Dashboard) ResumePlacement(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	placement, err := d.tenancy.SetPublisherPlacementPaused(r.Context(), publisherID, r.PathValue("placementId"), false)
	if err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newPlacementResponse(placement))
}
