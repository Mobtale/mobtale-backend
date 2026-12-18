package handlers

import "github.com/Mobtale/mobtale-backend/internal/verification/models"

type completionResponse struct {
	EngagementID   string `json:"engagementId"`
	Status         string `json:"status"`
	CreditsEarned  int64  `json:"creditsEarned"`
	BalanceCredits int64  `json:"balanceCredits"`
}

func newCompletionResponse(c models.Completion) completionResponse {
	return completionResponse{
		EngagementID:   c.EngagementID,
		Status:         models.StatusVerified,
		CreditsEarned:  c.CreditsEarned,
		BalanceCredits: c.BalanceCredits,
	}
}
