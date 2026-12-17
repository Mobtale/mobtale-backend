package models

import "errors"

var (
	ErrInvalidCursor = errors.New("credits: cursor is not one this server issued")
	ErrInvalidLimit  = errors.New("credits: limit must be a whole number of 1 or more")
	// ErrBudgetExhausted means the campaign's budget can no longer pay this
	// engagement, for example because the campaign ended and was refunded.
	ErrBudgetExhausted = errors.New("credits: the campaign's budget cannot pay this engagement")
)
