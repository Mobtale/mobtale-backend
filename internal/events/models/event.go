package models

import "time"

// Event is one analytics event as the SDK sent it. Sequence is nil when the
// SDK left it out. DeliveryToken is the signed deliveryId from an ad
// response, not yet checked.
type Event struct {
	EventID       string
	Sequence      *int64
	Name          string
	OccurredAt    time.Time
	DeliveryToken string
	EngagementID  string
	Properties    map[string]any
}
