package models

import "time"

// VerifiedEngagement is a paid completion, for the partner to hear about.
type VerifiedEngagement struct {
	EngagementID   string
	CampaignID     string
	PartnerUserID  string
	PublisherID    string
	AppID          string
	Environment    string
	CreditsEarned  int64
	BalanceCredits int64
	VerifiedAt     time.Time
}
