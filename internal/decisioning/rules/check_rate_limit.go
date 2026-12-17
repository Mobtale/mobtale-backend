package rules

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

// CheckRateLimit refuses an ad request when the user's window is already
// full. They are told to retry once the oldest request leaves the window, and
// never sooner than a second.
func CheckRateLimit(recent models.RecentRequests, limit int, window time.Duration, now time.Time) error {
	if recent.Count < limit {
		return nil
	}
	return models.RateLimitedError{RetryAfter: max(recent.Oldest.Add(window).Sub(now), time.Second)}
}
