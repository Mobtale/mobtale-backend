package models

const (
	AccountBrandCash        = "brand_cash"
	AccountCampaignBudget   = "campaign_budget"
	AccountUserCredits      = "user_credits"
	AccountRedeemedCredits  = "redeemed_credits"
	AccountPublisherPayable = "publisher_payable"
	AccountMobtaleRevenue   = "mobtale_revenue"
	AccountSettlement       = "settlement"
	// AccountSandboxFunding pays sandbox rewards, one per publisher. It may go
	// negative: sandbox credits are play money and never settle.
	AccountSandboxFunding = "sandbox_funding"
)

const DefaultCurrency = "INR"
