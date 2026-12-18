package models

const (
	StatusPending   = "pending"
	StatusDelivered = "delivered"
	StatusFailed    = "failed"
	// StatusSkipped is an event whose publisher had no endpoint for its
	// environment when it came up for sending.
	StatusSkipped = "skipped"
)
