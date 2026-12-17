package services_test

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

// Limits high enough that only the rate limit tests reach them.
func testSettings(ttl time.Duration) models.Settings {
	return models.Settings{TTL: ttl, RateWindow: time.Minute, PerAppLimit: 1000, PerUserLimit: 1000}
}
