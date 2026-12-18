package models

import "errors"

var (
	ErrInvalidAmount     = errors.New("payouts: amountPaise must be a whole number of 1 or more")
	ErrInvalidPayoutRef  = errors.New("payouts: payoutRef must be 1 to 128 characters")
	ErrPublisherNotFound = errors.New("payouts: publisher not found")
	ErrInvalidCursor     = errors.New("payouts: cursor is not one this API gave out")
	// ErrExceedsPayable means the payout is more than Mobtale owes the
	// publisher now, redeemed credits and revenue share together.
	ErrExceedsPayable = errors.New("payouts: amount is more than the publisher is owed")
	// ErrPayoutRefReused means the reference was already recorded with
	// another amount.
	ErrPayoutRefReused = errors.New("payouts: payoutRef already recorded with another amount")
)
