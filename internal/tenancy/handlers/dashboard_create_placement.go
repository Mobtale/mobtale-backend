package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// CreatePlacement is POST /v1/dashboard/apps/{appId}/placements.
func (d *Dashboard) CreatePlacement(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	var req struct {
		Name     string   `json:"name"`
		GigTypes []string `json:"gigTypes"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	placement, err := d.tenancy.CreatePublisherPlacement(r.Context(), publisherID, r.PathValue("appId"), req.Name, req.GigTypes)
	if err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, newPlacementResponse(placement))
}
