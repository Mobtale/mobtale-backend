package models

// AudienceTotals counts distinct users over a whole range: served a gig,
// started one, and with at least one (or more than one) engagement verified
// and not reversed. Verified counts those engagements. ActiveUsers ignores
// the campaign filter, since opening the app isn't about a campaign.
type AudienceTotals struct {
	UsersReached  int64
	UsersStarted  int64
	UsersVerified int64
	RepeatUsers   int64
	Verified      int64
	// ActiveUsers started an SDK session on any day of the range.
	ActiveUsers int64
}
