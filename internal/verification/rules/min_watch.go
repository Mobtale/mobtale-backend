package rules

import "time"

const fullBasisPoints = 10000

// MinWatch is how long must pass between start and completion for a video
// of durationMs.
func MinWatch(durationMs, basisPoints int64) time.Duration {
	return time.Duration(durationMs*basisPoints/fullBasisPoints) * time.Millisecond
}
