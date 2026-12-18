package models

import "errors"

var (
	ErrMissingDeliveryID     = errors.New("verification: deliveryId is required")
	ErrInvalidIdempotencyKey = errors.New("verification: idempotencyKey must be 1 to 128 characters")
	ErrMissingStartToken     = errors.New("verification: startToken is required")
	ErrInvalidAnswer         = errors.New("verification: answerOptionId is not one of the poll's options")
	ErrDeliveryInvalid       = errors.New("verification: deliveryId is unknown, expired or not issued to this user")
	ErrStartTokenInvalid     = errors.New("verification: start token is invalid or expired")
	ErrEngagementNotFound    = errors.New("verification: engagement not found")
	ErrCampaignNotActive     = errors.New("verification: the campaign is not running")
	ErrFraudDetected         = errors.New("verification: completion rejected")
	ErrIdempotencyConflict   = errors.New("verification: engagement already completed with another idempotencyKey")
	ErrDailyCapReached       = errors.New("verification: daily completion cap reached")
	ErrBudgetExhausted       = errors.New("verification: the campaign's budget cannot pay this engagement")
	ErrInvalidReversalReason = errors.New("verification: reason must be fraud, brand_refund or mistake")
	ErrEngagementNotVerified = errors.New("verification: only a verified engagement can be reversed")
	// ErrCreditsSpent means the user already spent or reserved the credits
	// the engagement paid, so they cannot be taken back.
	ErrCreditsSpent = errors.New("verification: the user already spent or reserved these credits")
	// ErrReversalNotCovered means an account the payment went to no longer
	// holds its share, for example a publisher that was already paid out.
	ErrReversalNotCovered = errors.New("verification: an account this engagement paid no longer holds its share")
)
