package models

// TransactionFilter picks a page of a publisher's engagements or
// redemptions. Empty fields match everything; app and campaign apply to
// engagements only.
type TransactionFilter struct {
	PublisherID string
	Status      string
	Environment string
	AppID       string
	CampaignID  string
	Limit       int
	Cursor      string
}
