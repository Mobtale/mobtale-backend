package models

import "time"

type NewCampaign struct {
	BrandID       string
	Name          string
	GigType       string
	PricePaise    int64
	RewardCredits int64
	// DailyBudgetPaise is optional.
	DailyBudgetPaise *int64
	StartsAt         time.Time
	EndsAt           *time.Time
	PlacementIDs     []string
	Creative         VideoCreative
	Poll             PollInput
}
