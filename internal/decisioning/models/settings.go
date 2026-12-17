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
}
