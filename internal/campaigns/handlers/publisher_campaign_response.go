package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

type publisherCampaignResponse struct {
	CampaignID    string                 `json:"campaignId"`
	Name          string                 `json:"name"`
	BrandID       string                 `json:"brandId"`
	BrandName     string                 `json:"brandName"`
	GigType       string                 `json:"gigType"`
	Status        string                 `json:"status"`
	Phase         string                 `json:"phase"`
	RewardCredits int64                  `json:"rewardCredits"`
	StartsAt      time.Time              `json:"startsAt"`
	EndsAt        *time.Time             `json:"endsAt,omitempty"`
	CreatedAt     time.Time              `json:"createdAt"`
	Placements    []placementRefResponse `json:"placements"`
}

func newPublisherCampaignResponse(c models.PublisherCampaign) publisherCampaignResponse {
	placements := make([]placementRefResponse, 0, len(c.Placements))
	for _, p := range c.Placements {
		placements = append(placements, newPlacementRefResponse(p))
	}
	return publisherCampaignResponse{
		CampaignID: c.ID, Name: c.Name, BrandID: c.BrandID, BrandName: c.BrandName, GigType: c.GigType,
		Status: c.Status, Phase: c.Phase, RewardCredits: c.RewardCredits, StartsAt: c.StartsAt, EndsAt: c.EndsAt,
		CreatedAt: c.CreatedAt, Placements: placements,
	}
}
