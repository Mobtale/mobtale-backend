package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (a *Admin) Fund(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AmountPaise    int64  `json:"amountPaise"`
		IdempotencyKey string `json:"idempotencyKey"`
	}
	if err := httpx.DecodeJSON(w, r, a.maxBodyBytes, &req); err != nil {
		writeCampaignError(w, r, a.log, err)
		return
	}
	campaign, err := a.campaigns.FundCampaign(r.Context(), r.PathValue("campaignId"), req.AmountPaise, req.IdempotencyKey)
	if err != nil {
		writeCampaignError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newCampaignResponse(campaign))
}
