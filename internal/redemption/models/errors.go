package models

import "errors"

var (
	ErrInvalidOrderRef       = errors.New("redemption: orderRef must be 1 to 128 characters")
	ErrInvalidAmount         = errors.New("redemption: amountCredits must be at least 1")
	ErrInvalidPartnerUserRef = errors.New("redemption: partnerUserRef is invalid")
	ErrInsufficientCredits   = errors.New("redemption: the user does not have enough available credits")
	ErrNotReserved           = errors.New("redemption: the redemption is no longer reserved")
	ErrNotFound              = errors.New("redemption: not found")
	ErrIdempotencyConflict   = errors.New("redemption: this orderRef was reserved for another user or amount")
	ErrInvalidOrderTotal     = errors.New("redemption: orderTotalPaise must be a whole number of paise from 1 to 10000000000000")
)
