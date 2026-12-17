package models

import "time"

// Delivery is the part of a delivered gig an engagement needs.
type Delivery struct {
	ID            string
	CampaignID    string
	PartnerUserID string
	PublisherID   string
	AppID         string
	Environment   string
	PricePaise    int64
	RewardCredits int64
	ExpiresAt     time.Time
}
