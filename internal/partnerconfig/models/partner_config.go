package models

import "time"

// PartnerConfig is what one partner app's SDK needs before it shows gigs.
type PartnerConfig struct {
	// PartnerID is the publisher's id; credits are scoped to it.
	PartnerID          string
	Environment        string
	MinSDKVersion      string
	CacheTTL           time.Duration
	Credit             Credit
	Theme              Theme
	DailyCompletionCap int
	Placements         []Placement
	BlockedBrandIDs    []string
}
