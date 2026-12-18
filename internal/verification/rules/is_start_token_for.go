package rules

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

// IsStartTokenFor says whether token is e's start token and still valid at now.
func IsStartTokenFor(key []byte, token string, e models.Engagement, now time.Time) bool {
	return IsSignedStartToken(key, token, e) && now.Before(e.StartTokenExpiresAt)
}
