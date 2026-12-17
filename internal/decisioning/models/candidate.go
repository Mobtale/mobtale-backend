package models

import "encoding/json"

// Candidate is a campaign that may serve on the placement now. Creative and
// Poll are kept in the shape the SDK receives.
type Candidate struct {
	CampaignID    string
	BrandID       string
	GigType       string
	PricePaise    int64
	RewardCredits int64
	// BudgetPaise is what is left of the campaign's budget.
	BudgetPaise int64
	// DailyBudgetPaise is nil when the campaign has no daily cap.
	DailyBudgetPaise *int64
	SpentTodayPaise  int64
	VideoDurationMs  int
	Creative         json.RawMessage
	Poll             json.RawMessage
}
