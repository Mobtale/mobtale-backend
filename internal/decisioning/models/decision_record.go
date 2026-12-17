package models

import "time"

// DecisionRecord is the decision log row: what was asked, of whom, and what
// came of it.
type DecisionRecord struct {
	ID             string
	SessionID      string
	PartnerUserID  string
	PublisherID    string
	AppID          string
	PlacementID    string
	Environment    string
	MaxGigs        int
	CandidateCount int
	EmptyReason    string
	CreatedAt      time.Time
}
