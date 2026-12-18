package models

import "time"

// Endpoint is where one publisher's backend hears about one environment.
type Endpoint struct {
	ID          string
	PublisherID string
	Environment string
	URL         string
	CreatedAt   time.Time
}
