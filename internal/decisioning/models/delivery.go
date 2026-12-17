package models

import "time"

// Delivery is one gig offered to one user. Price and reward are copied from
// the campaign when it is offered, so the user is paid what they were shown.
type Delivery struct {
	ID            string
	DecisionID    string
	CampaignID    string
	PartnerUserID string
	PublisherID   string
	AppID         string
	PlacementID   string
	Environment   string
	Rank          int
	PricePaise    int64
	RewardCredits int64
	ExpiresAt     time.Time
	CreatedAt     time.Time
}
