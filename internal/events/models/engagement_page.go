package models

type EngagementPage struct {
	Items []PublisherEngagement
	// NextCursor is empty on the last page.
	NextCursor string
}
