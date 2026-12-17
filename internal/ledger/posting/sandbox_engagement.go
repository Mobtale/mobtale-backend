package posting

import "github.com/Mobtale/mobtale-backend/internal/ledger/models"

// SandboxEngagement pays a sandbox user's reward from the publisher's sandbox
// funding, so no brand is charged and nothing is shared out.
func SandboxEngagement(sandboxFundingID, userCreditsID, rewardPaise int64) ([]models.Entry, error) {
	if rewardPaise <= 0 {
		return nil, models.ErrNonPositiveAmount
	}
	return []models.Entry{
		{AccountID: sandboxFundingID, Amount: -rewardPaise},
		{AccountID: userCreditsID, Amount: rewardPaise},
	}, nil
}
