package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

type campaignResponse struct {
	CampaignID    string               `json:"campaignId"`
	BrandID       string               `json:"brandId"`
	Name          string               `json:"name"`
	GigType       string               `json:"gigType"`
	Status        string               `json:"status"`
	PricePaise    int64                `json:"pricePaise"`
	RewardCredits int64                `json:"rewardCredits"`
	BudgetPaise   int64                `json:"budgetPaise"`
	DailyBudget   *int64               `json:"dailyBudgetPaise,omitempty"`
	SpentToday    int64                `json:"spentTodayPaise"`
	ServingNow    bool                 `json:"servingNow"`
	StartsAt      time.Time            `json:"startsAt"`
	EndsAt        *time.Time           `json:"endsAt,omitempty"`
	PlacementIDs  []string             `json:"placementIds"`
	Creative      models.VideoCreative `json:"creative"`
	Poll          models.Poll          `json:"poll"`
	CreatedAt     time.Time            `json:"createdAt"`
	UpdatedAt     time.Time            `json:"updatedAt"`
	EndedAt       *time.Time           `json:"endedAt,omitempty"`
	RefundedAt    *time.Time           `json:"refundedAt,omitempty"`
}

func newCampaignResponse(c models.Campaign) campaignResponse {
	return campaignResponse{
		CampaignID:    c.ID,
		BrandID:       c.BrandID,
		Name:          c.Name,
		GigType:       c.GigType,
		Status:        c.Status,
		PricePaise:    c.PricePaise,
		RewardCredits: c.RewardCredits,
		BudgetPaise:   c.BudgetPaise,
		DailyBudget:   c.DailyBudgetPaise,
		SpentToday:    c.SpentTodayPaise,
		ServingNow:    c.ServingNow,
		StartsAt:      c.StartsAt,
		EndsAt:        c.EndsAt,
		PlacementIDs:  c.PlacementIDs,
		Creative:      c.Creative,
		Poll:          c.Poll,
		CreatedAt:     c.CreatedAt,
		UpdatedAt:     c.UpdatedAt,
		EndedAt:       c.EndedAt,
		RefundedAt:    c.RefundedAt,
	}
}
