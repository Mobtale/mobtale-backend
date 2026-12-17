package models

import "time"

// EventRecord is an event checked and ready to store for its session.
// DeliveryID is empty when the SDK sent no deliveryId or one this user was
// not issued.
type EventRecord struct {
	ID           string
	Sequence     int64
	SDKEventID   string
	Name         string
	OccurredAt   time.Time
	DeliveryID   string
	EngagementID string
	// LinkedEngagementID is EngagementID when it names one of this user's
	// engagements, and empty otherwise.
	LinkedEngagementID string
	PropertiesJSON     []byte
}
