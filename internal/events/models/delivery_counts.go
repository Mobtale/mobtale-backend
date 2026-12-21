package models

// DeliveryCounts is what happened to ad requests: every request, the ones
// that got at least one gig, why the rest got none, and the gigs served.
type DeliveryCounts struct {
	Requests        int64
	Filled          int64
	NoGigs          int64
	DailyCapReached int64
	Paused          int64
	Served          int64
}
