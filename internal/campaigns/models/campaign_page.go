package models

type CampaignPage struct {
	Items []Campaign
	// NextCursor is empty on the last page.
	NextCursor string
}
