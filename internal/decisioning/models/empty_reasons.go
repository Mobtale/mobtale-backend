package models

const (
	// EmptyReasonNoGigs: nothing can serve on this placement now.
	EmptyReasonNoGigs = "NO_GIGS"
	// EmptyReasonDailyCapReached: the user has completed as many gigs today
	// as the partner allows.
	EmptyReasonDailyCapReached = "DAILY_CAP_REACHED"
	// EmptyReasonPaused: Mobtale has paused all gigs for now.
	EmptyReasonPaused = "PAUSED"
)
