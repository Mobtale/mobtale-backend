package models

type RedemptionPage struct {
	Items []PublisherRedemption
	// NextCursor is empty on the last page.
	NextCursor string
}
