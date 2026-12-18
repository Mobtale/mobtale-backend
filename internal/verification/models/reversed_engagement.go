package models

import "time"

// ReversedEngagement is an engagement whose payment an admin took back.
type ReversedEngagement struct {
	EngagementID    string
	Reason          string
	CreditsReversed int64
	ReversedAt      time.Time
}
