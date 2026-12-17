package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (a *Admin) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BrandID       string               `json:"brandId"`
		Name          string               `json:"name"`
		GigType       string               `json:"gigType"`
		PricePaise    int64                `json:"pricePaise"`
		RewardCredits int64                `json:"rewardCredits"`
		DailyBudget   *int64               `json:"dailyBudgetPaise"`
		StartsAt      time.Time            `json:"startsAt"`
		EndsAt        *time.Time           `json:"endsAt"`
		PlacementIDs  []string             `json:"placementIds"`
		Creative      models.VideoCreative `json:"creative"`
		Poll          struct {
			Question         string   `json:"question"`
			Options          []string `json:"options"`
			TimeLimitSeconds *int     `json:"timeLimitSeconds"`
		} `json:"poll"`
	}
	if err := httpx.DecodeJSON(w, r, a.maxBodyBytes, &req); err != nil {
		writeCampaignError(w, r, a.log, err)
		return
	}
	campaign, err := a.campaigns.CreateCampaign(r.Context(), models.NewCampaign{
		BrandID:          req.BrandID,
		Name:             req.Name,
		GigType:          req.GigType,
		PricePaise:       req.PricePaise,
		RewardCredits:    req.RewardCredits,
		DailyBudgetPaise: req.DailyBudget,
		StartsAt:         req.StartsAt,
		EndsAt:           req.EndsAt,
		PlacementIDs:     req.PlacementIDs,
		Creative:         req.Creative,
		Poll:             models.PollInput{Question: req.Poll.Question, OptionLabels: req.Poll.Options, TimeLimitSeconds: req.Poll.TimeLimitSeconds},
	})
	if err != nil {
		writeCampaignError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, newCampaignResponse(campaign))
}
