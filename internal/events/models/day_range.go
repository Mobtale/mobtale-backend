package models

import "time"

// DayRange is a run of whole days in the business time zone: FirstDay and
// LastDay as dates, and the instants from the start of the first to the end
// of the last.
type DayRange struct {
	FirstDay time.Time
	LastDay  time.Time
	Start    time.Time
	End      time.Time
}
