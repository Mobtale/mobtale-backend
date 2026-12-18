package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// List is GET /v1/admin/campaigns.
func (a *Admin) List(w http.ResponseWriter, r *http.Request) {
	filter, err := listFilterFrom(r)
	if err != nil {
		writeCampaignError(w, r, a.log, err)
		return
	}
	page, err := a.campaigns.ListCampaigns(r.Context(), filter)
	if err != nil {
		writeCampaignError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newCampaignPageResponse(page))
}
