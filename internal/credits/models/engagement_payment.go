package models

// EngagementPayment is what a verified engagement pays: the delivery's price
// out of the campaign's budget, its reward into the user's wallet.
type EngagementPayment struct {
	EngagementID    string
	CampaignID      string
	BrandName       string
	BudgetAccountID int64
	PartnerUserID   string
	PublisherID     string
	Environment     string
	PricePaise      int64
	RewardCredits   int64
}
