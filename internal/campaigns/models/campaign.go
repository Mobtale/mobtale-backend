package models

import "time"

type Campaign struct {
	ID              string
	BrandID         string
	Name            string
	GigType         string
	Status          string
	PricePaise      int64
	RewardCredits   int64
	BudgetAccountID int64
	BudgetPaise     int64
	// DailyBudgetPaise is nil when the campaign has no daily cap.
	DailyBudgetPaise *int64
	SpentTodayPaise  int64
	ServingNow       bool
	StartsAt         time.Time
	EndsAt           *time.Time
	PlacementIDs     []string
	Creative         VideoCreative
	Poll             Poll
	CreatedAt        time.Time
	UpdatedAt        time.Time
	EndedAt          *time.Time
	RefundedAt       *time.Time
}
