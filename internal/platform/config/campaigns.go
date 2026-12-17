package config

import "time"

type Campaigns struct {
	// DayLocation is where a day starts and ends for daily budgets and for
	// daily event summaries.
	DayLocation *time.Location
}
