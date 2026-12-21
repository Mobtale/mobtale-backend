package models

// What became of an engagement, as a publisher sees it. Reversed is a
// verified engagement whose payment was taken back.
const (
	EngagementStarted  = "started"
	EngagementVerified = "verified"
	EngagementRejected = "rejected"
	EngagementReversed = "reversed"
)
