package models

type PublisherCampaignPage struct {
	Items []PublisherCampaign
	// NextCursor is empty on the last page.
	NextCursor string
}
