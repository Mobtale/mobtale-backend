package posting

import "github.com/Mobtale/mobtale-backend/internal/ledger/models"

// ExpireCredits moves expired credits out of a user's wallet to the account
// that holds their value.
func ExpireCredits(userCreditsID, expiredToID, amount int64) ([]models.Entry, error) {
	if amount <= 0 {
		return nil, models.ErrNonPositiveAmount
	}
	return []models.Entry{
		{AccountID: userCreditsID, Amount: -amount},
		{AccountID: expiredToID, Amount: amount},
	}, nil
}
