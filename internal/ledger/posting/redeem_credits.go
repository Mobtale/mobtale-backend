package posting

import "github.com/Mobtale/mobtale-backend/internal/ledger/models"

func RedeemCredits(userCreditsID, redeemedCreditsID, amount int64) ([]models.Entry, error) {
	if amount <= 0 {
		return nil, models.ErrNonPositiveAmount
	}
	return []models.Entry{
		{AccountID: userCreditsID, Amount: -amount},
		{AccountID: redeemedCreditsID, Amount: amount},
	}, nil
}
