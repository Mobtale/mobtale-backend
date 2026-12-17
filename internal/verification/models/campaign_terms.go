package models

// CampaignTerms is what verification checks a completion against and pays it
// from.
type CampaignTerms struct {
	ID              string
	Active          bool
	BrandName       string
	BudgetAccountID int64
	VideoDurationMs int64
	PollOptionIDs   []string
}
