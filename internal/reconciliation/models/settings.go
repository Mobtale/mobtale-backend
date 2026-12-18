package models

import "time"

type Settings struct {
	// CreditValuePaise is what one credit is worth, to compare credits with paise.
	CreditValuePaise int64
	// Lookback is how far back each run looks.
	Lookback time.Duration
	// MaxIssuesPerCheck caps what one check reports, so a broken day does not
	// flood the log.
	MaxIssuesPerCheck int
}
