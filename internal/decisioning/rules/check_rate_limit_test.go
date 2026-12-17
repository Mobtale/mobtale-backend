package rules_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestCheckRateLimit(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	if err := rules.CheckRateLimit(models.RecentRequests{Count: 29, Oldest: now.Add(-30 * time.Second)}, 30, time.Minute, now); err != nil {
		t.Fatalf("under the limit: %v", err)
	}
	err := rules.CheckRateLimit(models.RecentRequests{Count: 30, Oldest: now.Add(-40 * time.Second)}, 30, time.Minute, now)
	var limited models.RateLimitedError
	if !errors.As(err, &limited) || !errors.Is(err, models.ErrRateLimited) || limited.RetryAfter != 20*time.Second {
		t.Fatalf("at the limit: %v", err)
	}
	err = rules.CheckRateLimit(models.RecentRequests{Count: 30, Oldest: now.Add(-time.Minute)}, 30, time.Minute, now)
	if !errors.As(err, &limited) || limited.RetryAfter != time.Second {
		t.Fatalf("window just freeing up should wait a second: %v", err)
	}
}
