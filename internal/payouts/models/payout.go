package models

import "time"

// Payout is money sent to a publisher. OwedPaise is what Mobtale still owes
// the publisher now, and Replayed says the payout was
// already recorded by an earlier request.
type Payout struct {
	ID          string
	PublisherID string
	PayoutRef   string
	AmountPaise int64
	CreatedAt   time.Time
	OwedPaise   int64
	Replayed    bool
}
