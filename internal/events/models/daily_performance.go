package models

import "time"

// DailyPerformance is one campaign's funnel in one app on one day.
type DailyPerformance struct {
	Day         time.Time
	PublisherID string
	AppID       string
	Environment string
	CampaignID  string
	Counts      PerformanceCounts
}
