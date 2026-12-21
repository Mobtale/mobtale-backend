package models

import "time"

// PublisherEngagement is one engagement in a publisher's app. EarnedPaise is
// the share the ledger booked for the publisher when it was verified, still
// shown once reversed so the reversal can be read against it. Why a
// completion was rejected is never shown.
type PublisherEngagement struct {
	ID             string
	Status         string
	StartedAt      time.Time
	CompletedAt    *time.Time
	ReversedAt     *time.Time
	ReversalReason string
	Environment    string
	AppID          string
	AppName        string
	PlacementID    string
	PlacementName  string
	CampaignID     string
	CampaignName   string
	BrandName      string
	RewardCredits  int64
	EarnedPaise    int64
}
