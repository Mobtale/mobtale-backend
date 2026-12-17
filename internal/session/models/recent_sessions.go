package models

import "time"

// RecentSessions counts sessions in the current rate window and says how long
// until the oldest of them leaves it.
type RecentSessions struct {
	Count     int
	FreesUpIn time.Duration
}
