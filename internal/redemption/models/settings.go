package models

import "time"

type Settings struct {
	// TTL is how long reserved credits stay held before they are released.
	TTL time.Duration
	// CreditValuePaise turns credits into paise when a redemption is reserved.
	CreditValuePaise int64
}
