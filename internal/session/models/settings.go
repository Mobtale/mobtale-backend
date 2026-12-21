package models

import "time"

// Settings come from config. A partner app may create at most PerAppLimit
// sessions, and one user at most PerUserLimit, in any RateWindow.
type Settings struct {
	TTL          time.Duration
	RateWindow   time.Duration
	PerAppLimit  int
	PerUserLimit int
	// DayZone is the business time zone a session's day is counted in, for
	// daily active users; empty means UTC.
	DayZone string
	// DailyUsersRetention is how long those day rows are kept; 0 keeps them.
	DailyUsersRetention time.Duration
}
