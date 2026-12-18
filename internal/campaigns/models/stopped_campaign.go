package models

import "time"

// StoppedCampaign is a serving campaign that was just paused or ended, with
// the placements it was running on grouped by their publisher.
type StoppedCampaign struct {
	CampaignID string
	BrandID    string
	Status     string
	// PlacementsByPublisher lists the campaign's placements under each
	// publisher whose app holds them.
	PlacementsByPublisher map[string][]string
	At                    time.Time
}
