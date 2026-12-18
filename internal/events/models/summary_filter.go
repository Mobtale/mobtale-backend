package models

import "time"

// SummaryFilter picks daily summaries from From to To, both dates included.
// Empty fields match everything. BrandID keeps only the rows of that brand's
// campaigns.
type SummaryFilter struct {
	From        time.Time
	To          time.Time
	BrandID     string
	PublisherID string
	AppID       string
	CampaignID  string
	Environment string
}
