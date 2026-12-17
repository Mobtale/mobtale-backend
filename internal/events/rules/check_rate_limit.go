package rules

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// CheckRateLimit refuses a batch that would take the session past its limit
// for the window. The SDK is told to retry once the oldest event leaves the
// window, and never sooner than a second.
func CheckRateLimit(recent models.RecentEvents, incoming, limit int, window time.Duration, now time.Time) error {
	if recent.Count+incoming <= limit {
		return nil
	}
	if recent.Count == 0 {
		return models.RateLimitedError{RetryAfter: window}
	}
	return models.RateLimitedError{RetryAfter: max(recent.Oldest.Add(window).Sub(now), time.Second)}
}
