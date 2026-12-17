package models

import "time"

type Settings struct {
	MaxGigs         int
	DeliveryTTL     time.Duration
	EmptyRetryAfter time.Duration
	// PacingSlackBasisPoints lets a campaign run this far ahead of an even
	// spread of its daily budget (1000 = 10% of the daily budget).
	PacingSlackBasisPoints int64
	// DayLocation decides where a day starts, as for campaign daily budgets.
	DayLocation *time.Location
	SigningKey  []byte
	// UserDailyCompletionCap is how many gigs one user may complete per day
	// with one partner; at the cap they get DAILY_CAP_REACHED.
	UserDailyCompletionCap int
	// UserCampaignDailyCompletionCap is how many times one user may complete
	// the same campaign per day.
	UserCampaignDailyCompletionCap int
	// One user may make at most RequestLimit ad requests in any RateWindow.
	RateWindow   time.Duration
	RequestLimit int
}
