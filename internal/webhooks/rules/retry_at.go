package rules

import "time"

// RetryAt is when to try again after attempts failed attempts: base, then
// doubling each time, never more than max.
func RetryAt(attempts int, base, max time.Duration, now time.Time) time.Time {
	wait := base
	for i := 1; i < attempts && wait < max; i++ {
		wait *= 2
	}
	if wait > max {
		wait = max
	}
	return now.Add(wait)
}
