package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// ChangeStatus returns the handler for one lifecycle action, such as approve.
func (a *Admin) ChangeStatus(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		campaign, err := a.campaigns.ChangeCampaignStatus(r.Context(), r.PathValue("campaignId"), action)
		if err != nil {
			writeCampaignError(w, r, a.log, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, newCampaignResponse(campaign))
	}
}
