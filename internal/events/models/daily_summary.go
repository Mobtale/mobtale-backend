package models

import "time"

// DailySummary counts one day's events of one name for one app, and for one
// campaign when the events were linked to its deliveries. Users and Sessions
// are distinct within the day.
type DailySummary struct {
	Day         time.Time
	PublisherID string
	AppID       string
	Environment string
	CampaignID  string
	Name        string
	Events      int64
	Users       int64
	Sessions    int64
}
