package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

type engagementBody struct {
	EngagementID   string     `json:"engagementId"`
	Status         string     `json:"status"`
	StartedAt      time.Time  `json:"startedAt"`
	CompletedAt    *time.Time `json:"completedAt,omitempty"`
	ReversedAt     *time.Time `json:"reversedAt,omitempty"`
	ReversalReason string     `json:"reversalReason,omitempty"`
	Environment    string     `json:"environment"`
	AppID          string     `json:"appId"`
	AppName        string     `json:"appName"`
	PlacementID    string     `json:"placementId"`
	PlacementName  string     `json:"placementName"`
	CampaignID     string     `json:"campaignId"`
	CampaignName   string     `json:"campaignName"`
	BrandName      string     `json:"brandName"`
	RewardCredits  int64      `json:"rewardCredits"`
	EarnedPaise    int64      `json:"earnedPaise"`
}

func newEngagementBody(e models.PublisherEngagement) engagementBody {
	return engagementBody{
		EngagementID: e.ID, Status: e.Status, StartedAt: e.StartedAt, CompletedAt: e.CompletedAt, ReversedAt: e.ReversedAt,
		ReversalReason: e.ReversalReason, Environment: e.Environment, AppID: e.AppID, AppName: e.AppName,
		PlacementID: e.PlacementID, PlacementName: e.PlacementName, CampaignID: e.CampaignID, CampaignName: e.CampaignName,
		BrandName: e.BrandName, RewardCredits: e.RewardCredits, EarnedPaise: e.EarnedPaise,
	}
}
