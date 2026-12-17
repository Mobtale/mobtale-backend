package config

import "time"

type Verification struct {
	// StartTokenTTL is how long after starting a gig its completion is still
	// accepted, so completions queued offline count.
	StartTokenTTL time.Duration
	// MinWatchBasisPoints is how much of the video's length must pass between
	// start and completion (9500 = 95%).
	MinWatchBasisPoints int
}
