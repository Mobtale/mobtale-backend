package models

import "time"

type Settings struct {
	// SigningKey signs start tokens. It is the delivery signing key; start
	// tokens sign a different version string, so the two never match.
	SigningKey []byte
	// StartTokenTTL is how long a started engagement can still be completed,
	// so completions queued offline are accepted.
	StartTokenTTL time.Duration
	// MinWatchBasisPoints is how much of the video's length must pass between
	// start and completion (9500 = 95%).
	MinWatchBasisPoints int64
}
