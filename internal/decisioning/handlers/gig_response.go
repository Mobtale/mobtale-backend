package handlers

import (
	"encoding/json"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

type gigResponse struct {
	DeliveryID               string          `json:"deliveryId"`
	DeliveryExpiresAt        time.Time       `json:"deliveryExpiresAt"`
	GigType                  string          `json:"gigType"`
	Brand                    brandResponse   `json:"brand"`
	RewardCredits            int64           `json:"rewardCredits"`
	EstimatedDurationSeconds int             `json:"estimatedDurationSeconds"`
	Creative                 json.RawMessage `json:"creative"`
	Poll                     json.RawMessage `json:"poll"`
}

func newGigResponse(g models.Gig) gigResponse {
	return gigResponse{
		DeliveryID:               g.DeliveryToken,
		DeliveryExpiresAt:        g.DeliveryExpiresAt,
		GigType:                  g.Candidate.GigType,
		Brand:                    brandResponse{BrandID: g.Candidate.BrandID, Name: g.BrandName},
		RewardCredits:            g.Candidate.RewardCredits,
		EstimatedDurationSeconds: g.EstimatedDurationSeconds,
		Creative:                 g.Candidate.Creative,
		Poll:                     g.Candidate.Poll,
	}
}
