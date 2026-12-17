package models

import "time"

// Decision is the answer to one ad request. When Gigs is empty, EmptyReason
// says why and RetryAt says when asking again may help.
type Decision struct {
	ID          string
	Gigs        []Gig
	EmptyReason string
	RetryAt     *time.Time
}
