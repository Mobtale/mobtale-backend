package models

import "time"

// Engagement is a user starting a delivered gig and, once decided, its
// completion. DeviceIDHash never leaves the server.
type Engagement struct {
	ID                  string
	DeliveryID          string
	CampaignID          string
	PartnerUserID       string
	PublisherID         string
	AppID               string
	Environment         string
	DeviceIDHash        string
	PricePaise          int64
	RewardCredits       int64
	Status              string
	StartedAt           time.Time
	StartTokenExpiresAt time.Time
	CompletedAt         *time.Time
	CompletionKey       string
	AnswerOptionID      string
	RejectionReason     string
	CreditsEarned       int64
	BalanceCreditsAfter int64
	// ReversedAt is set once an admin reversed the payment; ReversalReason
	// says why.
	ReversedAt     *time.Time
	ReversalReason string
}
