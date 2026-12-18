package config

import "time"

type Browser struct {
	// AllowedOrigins may call the SDK routes from a browser, such as the
	// hosted Gig UI. Empty keeps browser calls off.
	AllowedOrigins []string
	// PreflightMaxAge is how long a browser may reuse a preflight answer.
	PreflightMaxAge time.Duration
}
