package models

const (
	AccountBrandCash       = "brand_cash"
	AccountCampaignBudget  = "campaign_budget"
	AccountUserCredits     = "user_credits"
	AccountRedeemedCredits = "redeemed_credits"
	// AccountExpiredCredits holds the value of a publisher's live credits that
	// expired unspent, until it is settled to whoever keeps it.
	AccountExpiredCredits   = "expired_credits"
	AccountPublisherPayable = "publisher_payable"
	AccountMobtaleRevenue   = "mobtale_revenue"
	AccountSettlement       = "settlement"
	// AccountSandboxFunding pays sandbox rewards, one per publisher. It may go
	// negative: sandbox credits are play money and never settle.
	AccountSandboxFunding = "sandbox_funding"
)

const DefaultCurrency = "INR"
