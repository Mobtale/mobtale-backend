package rules

import "time"

// StartOfDay is midnight of now's date in loc, where daily budgets reset.
func StartOfDay(now time.Time, loc *time.Location) time.Time {
	local := now.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
}
