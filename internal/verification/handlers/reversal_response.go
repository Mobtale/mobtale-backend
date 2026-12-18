package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

type reversalResponse struct {
	EngagementID    string    `json:"engagementId"`
	Reason          string    `json:"reason"`
	CreditsReversed int64     `json:"creditsReversed"`
	ReversedAt      time.Time `json:"reversedAt"`
}

func newReversalResponse(r models.ReversedEngagement) reversalResponse {
	return reversalResponse{EngagementID: r.EngagementID, Reason: r.Reason, CreditsReversed: r.CreditsReversed, ReversedAt: r.ReversedAt.UTC()}
}
