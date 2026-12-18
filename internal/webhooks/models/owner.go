package models

// Owner is the publisher and environment a partner's API secret speaks for:
// the one endpoint that partner may read or set.
type Owner struct {
	PublisherID string
	Environment string
}
