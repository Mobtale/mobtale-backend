package models

import "time"

type Settings struct {
	// SigningKey derives each endpoint's signing secret. Webhooks are off without one.
	SigningKey string
	// Timeout bounds one delivery attempt.
	Timeout time.Duration
	// MaxAttempts is how many times an event is tried before it is marked failed.
	MaxAttempts int
	// RetryBase is the wait after the first failed attempt; each later wait
	// doubles, up to RetryMax.
	RetryBase time.Duration
	RetryMax  time.Duration
	// Lease is how long a claimed event is kept from other workers while it
	// is being sent. It must be longer than Timeout.
	Lease time.Duration
	// AllowInsecureURLs lets endpoints use http://, for local development only.
	AllowInsecureURLs bool
	// AllowPrivateAddresses lets endpoints be localhost or a private network
	// address, for local development only. Without it an endpoint must be
	// public, so no one can point webhooks at Mobtale's own network.
	AllowPrivateAddresses bool
}
