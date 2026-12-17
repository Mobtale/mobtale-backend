package config

import "time"

type Decisioning struct {
	MaxGigs         int
	DeliveryTTL     time.Duration
	EmptyRetryAfter time.Duration
	// PacingSlackBasisPoints lets a campaign run ahead of an even spread of
	// its daily budget by this share of it (1000 = 10%).
	PacingSlackBasisPoints int
	// SigningKey signs every deliveryId. Empty turns ad requests off.
	SigningKey string
}
