package config

import "time"

type Decisioning struct {
	MaxGigs         int
	DeliveryTTL     time.Duration
	EmptyRetryAfter time.Duration
	// PacingSlackBasisPoints lets a campaign run ahead of an even spread of
	// its daily budget by this share of it (1000 = 10%).
	PacingSlackBasisPoints int
	// SigningKey signs every deliveryId. Empty turns ad requests off.
	SigningKey string
	// UserDailyCompletionCap is how many gigs one user may complete per day
	// with one partner before ad requests return DAILY_CAP_REACHED.
	UserDailyCompletionCap int
	// UserCampaignDailyCompletionCap is how many times one user may complete
	// the same campaign per day.
	UserCampaignDailyCompletionCap int
	// One user may make at most RequestLimit ad requests in any RateWindow.
	RateWindow   time.Duration
	RequestLimit int
}
