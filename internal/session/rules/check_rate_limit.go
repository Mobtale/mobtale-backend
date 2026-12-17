package rules

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

// CheckRateLimit refuses a new session when the window is already full. The
// caller is told to retry once the oldest session leaves the window, and
// never sooner than a second.
func CheckRateLimit(recent models.RecentSessions, limit int) error {
	if recent.Count < limit {
		return nil
	}
	return models.RateLimitedError{RetryAfter: max(recent.FreesUpIn, time.Second)}
}
