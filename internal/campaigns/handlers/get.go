package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (a *Admin) Get(w http.ResponseWriter, r *http.Request) {
	campaign, err := a.campaigns.GetCampaign(r.Context(), r.PathValue("campaignId"))
	if err != nil {
		writeCampaignError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newCampaignResponse(campaign))
}
