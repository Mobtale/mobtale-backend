package models

type PublisherCampaignFilter struct {
	PublisherID string
	// Phase is empty for every phase.
	Phase  string
	Limit  int
	Cursor string
}
