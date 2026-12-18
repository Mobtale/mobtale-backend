package models

import "time"

// Balance is a user's wallet with one partner, in credits.
type Balance struct {
	BalanceCredits int64
	// ReservedCredits are held by open redemptions.
	ReservedCredits  int64
	AvailableCredits int64
	AsOf             time.Time
}
