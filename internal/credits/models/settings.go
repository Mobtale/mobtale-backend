package models

import "time"

type Settings struct {
	// CreditValuePaise is what one credit is worth. Wallets hold paise, so a
	// balance in credits is its paise divided by this.
	CreditValuePaise int64
	CreditName       string
	// CreditIconURL may be empty.
	CreditIconURL string
	// PublisherShareBasisPoints is the publisher's share of what is left of
	// an engagement's price after the user's reward (5000 = half).
	PublisherShareBasisPoints int64
	PageSizeDefault           int
	PageSizeMax               int
	// ExpireAfter is how long earned credits last before the worker expires
	// what is left of them, oldest first. Zero means credits never expire.
	ExpireAfter time.Duration
}
