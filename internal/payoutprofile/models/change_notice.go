package models

import "time"

// ChangeNotice names who changed a publisher's details and when, and nothing
// of the details themselves.
type ChangeNotice struct {
	PublisherID string
	ChangedBy   string
	ChangedAt   time.Time
}
