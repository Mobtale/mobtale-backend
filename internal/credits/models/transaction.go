package models

import "time"

// Transaction is one change to a user's wallet. AmountCredits is signed.
type Transaction struct {
	ID            string
	Type          string
	AmountCredits int64
	// BrandName is set for earned credits, OrderRef for redeemed ones.
	BrandName string
	OrderRef  string
	CreatedAt time.Time
}
