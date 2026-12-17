package rules

import (
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

func TestCheckRateLimit(t *testing.T) {
	if err := CheckRateLimit(models.RecentSessions{Count: 2}, 3); err != nil {
		t.Fatalf("under the limit: %v", err)
	}
	var limited models.RateLimitedError
	err := CheckRateLimit(models.RecentSessions{Count: 3, FreesUpIn: 42 * time.Second}, 3)
	if !errors.Is(err, models.ErrRateLimited) || !errors.As(err, &limited) || limited.RetryAfter != 42*time.Second {
		t.Fatalf("at the limit: %v", err)
	}
	if err := CheckRateLimit(models.RecentSessions{Count: 9, FreesUpIn: 10 * time.Millisecond}, 3); !errors.As(err, &limited) || limited.RetryAfter != time.Second {
		t.Fatalf("RetryAfter must be at least a second: %v", err)
	}
}
