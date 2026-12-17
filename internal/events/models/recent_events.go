package models

import "time"

// RecentEvents is how many events a session sent in the rate window, and
// when the oldest of them arrived.
type RecentEvents struct {
	Count  int
	Oldest time.Time
}
