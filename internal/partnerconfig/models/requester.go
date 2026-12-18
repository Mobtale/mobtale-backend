package models

// Requester is the partner app a checked SDK session belongs to.
type Requester struct {
	PublisherID string
	AppID       string
	Environment string
}
