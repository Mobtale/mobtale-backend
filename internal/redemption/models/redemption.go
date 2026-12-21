package models

import "time"

type Redemption struct {
	ID            string
	PublisherID   string
	Environment   string
	PartnerUserID string
	OrderRef      string
	AmountCredits int64
	AmountPaise   int64
	Status        string
	CreatedAt     time.Time
	ExpiresAt     time.Time
	DecidedAt     *time.Time
	// OrderTotalPaise is what the partner said the order came to, when it said so on confirm.
	OrderTotalPaise *int64
}
