package models

import "time"

type DayCommerce struct {
	Day    time.Time
	Counts CommerceCounts
}
