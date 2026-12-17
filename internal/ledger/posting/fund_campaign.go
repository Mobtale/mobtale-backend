package posting

import "github.com/Mobtale/mobtale-backend/internal/ledger/models"

func FundCampaign(brandCashID, campaignBudgetID, amount int64) ([]models.Entry, error) {
	if amount <= 0 {
		return nil, models.ErrNonPositiveAmount
	}
	return []models.Entry{
		{AccountID: brandCashID, Amount: -amount},
		{AccountID: campaignBudgetID, Amount: amount},
	}, nil
}
