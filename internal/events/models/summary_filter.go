package models

import "time"

// SummaryFilter picks daily summaries from From to To, both dates included.
// Empty fields match everything.
type SummaryFilter struct {
	From        time.Time
	To          time.Time
	PublisherID string
	AppID       string
	CampaignID  string
	Environment string
}
