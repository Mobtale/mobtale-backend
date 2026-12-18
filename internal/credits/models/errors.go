package models

import "errors"

var (
	ErrInvalidCursor = errors.New("credits: cursor is not one this server issued")
	ErrInvalidLimit  = errors.New("credits: limit must be a whole number of 1 or more")
	// ErrBudgetExhausted means the campaign's budget can no longer pay this
	// engagement, for example because the campaign ended and was refunded.
	ErrBudgetExhausted = errors.New("credits: the campaign's budget cannot pay this engagement")
	// ErrInsufficientCredits means the wallet holds less than a spend asks.
	ErrInsufficientCredits = errors.New("credits: the wallet holds fewer credits than this spend")
	// ErrEngagementNotPaid means no payment was posted for the engagement, so
	// there is nothing to reverse.
	ErrEngagementNotPaid = errors.New("credits: the engagement was never paid")
	// ErrReversalNotCovered means an account the payment went to no longer
	// holds its share, for example a publisher that was already paid out.
	ErrReversalNotCovered = errors.New("credits: an account the engagement paid no longer holds its share")
)
