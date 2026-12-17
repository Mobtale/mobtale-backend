package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

type engagementSessionResponse struct {
	EngagementID        string    `json:"engagementId"`
	StartToken          string    `json:"startToken"`
	StartedAt           time.Time `json:"startedAt"`
	StartTokenExpiresAt time.Time `json:"startTokenExpiresAt"`
}

func newEngagementSessionResponse(s models.Started) engagementSessionResponse {
	return engagementSessionResponse{
		EngagementID:        s.Engagement.ID,
		StartToken:          s.StartToken,
		StartedAt:           s.Engagement.StartedAt.UTC(),
		StartTokenExpiresAt: s.Engagement.StartTokenExpiresAt.UTC(),
	}
}
