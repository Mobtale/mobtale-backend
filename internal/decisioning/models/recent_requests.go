package models

import "time"

// RecentRequests is how many ad requests a user made in the rate window,
// and when the oldest of them was made.
type RecentRequests struct {
	Count  int
	Oldest time.Time
}
