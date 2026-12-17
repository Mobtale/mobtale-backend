package models

// Caller is the partner backend a request acts for, from its API secret.
// Credits belong to the publisher, so any of its apps may redeem them.
type Caller struct {
	PublisherID string
	Environment string
}
