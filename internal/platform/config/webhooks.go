package config

import "time"

// Webhooks are sent by the worker from the outbox to each publisher's
// endpoint. They are off when SigningKey is empty: nothing is written to the
// outbox and no endpoint can be set.
type Webhooks struct {
	// SigningKey derives every endpoint's signing secret. Changing it
	// changes every secret, so partners must be given new ones.
	SigningKey  string
	Timeout     time.Duration
	MaxAttempts int
	RetryBase   time.Duration
	RetryMax    time.Duration
	// Lease keeps an event from other workers while one sends it; it must be
	// longer than Timeout.
	Lease time.Duration
	// AllowInsecureURLs accepts http:// endpoints, for local development only.
	AllowInsecureURLs bool
	// AllowPrivateAddresses accepts endpoints on localhost or a private
	// network, for local development only.
	AllowPrivateAddresses bool
}
