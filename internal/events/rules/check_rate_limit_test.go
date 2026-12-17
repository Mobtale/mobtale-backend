package rules_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

func TestCheckRateLimit(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	recent := models.RecentEvents{Count: 8, Oldest: now.Add(-40 * time.Second)}
	if err := rules.CheckRateLimit(recent, 2, 10, time.Minute, now); err != nil {
		t.Fatalf("up to the limit: %v", err)
	}
	err := rules.CheckRateLimit(recent, 3, 10, time.Minute, now)
	var limited models.RateLimitedError
	if !errors.As(err, &limited) || !errors.Is(err, models.ErrRateLimited) || limited.RetryAfter != 20*time.Second {
		t.Fatalf("past the limit: %v", err)
	}
	err = rules.CheckRateLimit(models.RecentEvents{Count: 10, Oldest: now.Add(-time.Minute)}, 1, 10, time.Minute, now)
	if !errors.As(err, &limited) || limited.RetryAfter != time.Second {
		t.Fatalf("window just freeing up should wait a second: %v", err)
	}
	err = rules.CheckRateLimit(models.RecentEvents{}, 11, 10, time.Minute, now)
	if !errors.As(err, &limited) || limited.RetryAfter != time.Minute {
		t.Fatalf("a batch bigger than the limit should wait a window: %v", err)
	}
}
