package models

import "time"

// PublisherCampaign is a campaign as a publisher sees it: what runs in its
// apps and when, with none of the brand's money. Placements holds only the
// publisher's own placements.
type PublisherCampaign struct {
	ID            string
	Name          string
	BrandID       string
	BrandName     string
	GigType       string
	Status        string
	Phase         string
	RewardCredits int64
	StartsAt      time.Time
	EndsAt        *time.Time
	CreatedAt     time.Time
	Placements    []PlacementRef
}
