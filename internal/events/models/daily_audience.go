package models

import "time"

// DailyAudience counts distinct users on one day, so days cannot be summed.
type DailyAudience struct {
	Day           time.Time
	UsersReached  int64
	UsersVerified int64
}
