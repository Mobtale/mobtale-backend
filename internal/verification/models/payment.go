package models

// Payment is what a verified engagement asks the wallet to pay.
type Payment struct {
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
