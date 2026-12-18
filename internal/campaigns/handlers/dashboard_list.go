package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// List is GET /v1/dashboard/campaigns.
func (d *Dashboard) List(w http.ResponseWriter, r *http.Request) {
	viewer, ok := d.viewerFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "this caller may not see campaigns", false)
		return
	}
	filter, err := listFilterFrom(r)
	if err != nil {
		writeCampaignError(w, r, d.log, err)
		return
	}
	page, err := d.campaigns.ViewerCampaigns(r.Context(), viewer, filter)
	if err != nil {
		writeCampaignError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newCampaignPageResponse(page))
}
