package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
	"github.com/Mobtale/mobtale-backend/internal/session/services"
	tenancymodels "github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestCreateSessionLimitsEachUser(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	partner := mustPartner(t, pool, tenancymodels.EnvironmentSandbox)
	settings := testSettings(time.Minute)
	settings.PerUserLimit = 2
	sessions := services.NewSessions(pool, settings)

	for range 2 {
		if _, err := sessions.CreateSession(ctx, partner, "busy-user"); err != nil {
			t.Fatal(err)
		}
	}
	_, err := sessions.CreateSession(ctx, partner, "busy-user")
	var limited models.RateLimitedError
	if !errors.As(err, &limited) || !errors.Is(err, models.ErrRateLimited) {
		t.Fatalf("third session: err = %v, want RateLimitedError", err)
	}
	if limited.RetryAfter < time.Second || limited.RetryAfter > time.Minute {
		t.Fatalf("RetryAfter = %v, want between 1s and the 1m window", limited.RetryAfter)
	}
	if _, err := sessions.CreateSession(ctx, partner, "other-user"); err != nil {
		t.Fatalf("another user of the same app must not be limited: %v", err)
	}
}

func TestCreateSessionLimitsEachApp(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	partner := mustPartner(t, pool, tenancymodels.EnvironmentSandbox)
	settings := testSettings(time.Minute)
	settings.PerAppLimit = 3
	sessions := services.NewSessions(pool, settings)

	for _, ref := range []string{"a", "b", "c"} {
		if _, err := sessions.CreateSession(ctx, partner, ref); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := sessions.CreateSession(ctx, partner, "d"); !errors.Is(err, models.ErrRateLimited) {
		t.Fatalf("fourth session for the app: err = %v, want ErrRateLimited", err)
	}
	if _, err := sessions.CreateSession(ctx, mustPartner(t, pool, tenancymodels.EnvironmentSandbox), "d"); err != nil {
		t.Fatalf("another app must not be limited: %v", err)
	}
}

func TestCreateSessionLimitOnlyCountsTheWindow(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	partner := mustPartner(t, pool, tenancymodels.EnvironmentSandbox)
	settings := testSettings(time.Minute)
	settings.PerUserLimit = 1
	settings.RateWindow = 50 * time.Millisecond
	sessions := services.NewSessions(pool, settings)

	if _, err := sessions.CreateSession(ctx, partner, "u"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	if _, err := sessions.CreateSession(ctx, partner, "u"); err != nil {
		t.Fatalf("a session older than the window must not count: %v", err)
	}
}
