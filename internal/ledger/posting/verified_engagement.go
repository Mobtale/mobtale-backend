package posting

import "github.com/Mobtale/mobtale-backend/internal/ledger/models"

func VerifiedEngagement(accounts models.EngagementAccounts, split models.EngagementSplit) ([]models.Entry, error) {
	if !split.AddsUp() {
		return nil, models.ErrInvalidSplit
	}
	entries := []models.Entry{{AccountID: accounts.CampaignBudget, Amount: -split.PricePaise}}
	entries = appendIfPositive(entries, accounts.UserCredits, split.UserCredits)
	entries = appendIfPositive(entries, accounts.PublisherPayable, split.PublisherShare)
	entries = appendIfPositive(entries, accounts.MobtaleRevenue, split.MobtaleShare)
	return entries, nil
}

func appendIfPositive(entries []models.Entry, accountID, amount int64) []models.Entry {
	if amount <= 0 {
		return entries
	}
	return append(entries, models.Entry{AccountID: accountID, Amount: amount})
}
