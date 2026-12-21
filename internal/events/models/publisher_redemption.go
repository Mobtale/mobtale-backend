package models

import "time"

// PublisherRedemption is credits a publisher's user spent, or held for, one order.
type PublisherRedemption struct {
	ID            string
	OrderRef      string
	Environment   string
	AmountCredits int64
	AmountPaise   int64
	Status        string
	CreatedAt     time.Time
	DecidedAt     *time.Time
}
