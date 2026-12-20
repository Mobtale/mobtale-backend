package models

import "time"

// DailyPerformance is one campaign's funnel in one app on one day.
type DailyPerformance struct {
	Day          time.Time
	PublisherID  string
	AppID        string
	AppName      string
	Environment  string
	CampaignID   string
	CampaignName string
	Counts       PerformanceCounts
}
