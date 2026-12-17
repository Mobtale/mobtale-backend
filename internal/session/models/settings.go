package models

import "time"

// Settings come from config. A partner app may create at most PerAppLimit
// sessions, and one user at most PerUserLimit, in any RateWindow.
type Settings struct {
	TTL          time.Duration
	RateWindow   time.Duration
	PerAppLimit  int
	PerUserLimit int
}
