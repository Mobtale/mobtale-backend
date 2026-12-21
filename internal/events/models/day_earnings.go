package models

import "time"

type DayEarnings struct {
	Day    time.Time
	Counts EarningsCounts
}
