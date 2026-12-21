package models

import "time"

// DailyEarnings is what one campaign earned a publisher in one placement on
// the day its engagements were verified.
type DailyEarnings struct {
	Day           time.Time
	AppID         string
	AppName       string
	PlacementID   string
	PlacementName string
	Environment   string
	CampaignID    string
	CampaignName  string
	BrandName     string
	Counts        EarningsCounts
}
