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

func TestCreateSessionThenAuthenticate(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	partner := mustPartner(t, pool, tenancymodels.EnvironmentSandbox)
	sessions := services.NewSessions(pool, testSettings(15*time.Minute))

	before := time.Now()
	issued, err := sessions.CreateSession(ctx, partner, "user-42")
	if err != nil {
		t.Fatal(err)
	}
	if issued.Token == "" || issued.SessionID == "" || issued.Environment != partner.Environment {
		t.Fatalf("issued = %+v", issued)
	}
	if ttl := issued.ExpiresAt.Sub(before); ttl < 14*time.Minute || ttl > 16*time.Minute {
		t.Fatalf("expires in %v, want about 15m", ttl)
	}

	got, err := sessions.AuthenticateSession(ctx, issued.Token)
	if err != nil {
		t.Fatal(err)
	}
	if got.SessionID != issued.SessionID || got.PublisherID != partner.PublisherID || got.AppID != partner.AppID || got.Environment != partner.Environment || got.PartnerUserID == "" {
		t.Fatalf("identity = %+v", got)
	}
}

func TestSameRefIsOneUserPerPublisherAndEnvironment(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	sessions := services.NewSessions(pool, testSettings(time.Minute))
	userOf := func(p models.Partner, ref string) string {
		t.Helper()
		issued, err := sessions.CreateSession(ctx, p, ref)
		if err != nil {
			t.Fatal(err)
		}
		id, err := sessions.AuthenticateSession(ctx, issued.Token)
		if err != nil {
			t.Fatal(err)
		}
		return id.PartnerUserID
	}

	sandbox := mustPartner(t, pool, tenancymodels.EnvironmentSandbox)
	first, second := userOf(sandbox, "same-ref"), userOf(sandbox, "same-ref")
	if first != second {
		t.Fatalf("same publisher and ref gave two users: %s, %s", first, second)
	}
	if other := userOf(mustPartner(t, pool, tenancymodels.EnvironmentSandbox), "same-ref"); other == first {
		t.Fatal("another publisher's user with the same ref must be a different user")
	}
	live := sandbox
	live.Environment = tenancymodels.EnvironmentLive
	if liveUser := userOf(live, "same-ref"); liveUser == first {
		t.Fatal("sandbox and live users with the same ref must be different users")
	}
}

func TestAuthenticateRejectsBadSessions(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	short := services.NewSessions(pool, testSettings(time.Millisecond))
	expired, err := short.CreateSession(ctx, mustPartner(t, pool, tenancymodels.EnvironmentSandbox), "u1")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)

	sessions := services.NewSessions(pool, testSettings(time.Minute))
	partner := mustPartner(t, pool, tenancymodels.EnvironmentSandbox)
	revoked, err := sessions.CreateSession(ctx, partner, "u2")
	if err != nil {
		t.Fatal(err)
	}
	revoke(t, pool, partner.CredentialID)

	for name, token := range map[string]string{
		"expired":        expired.Token,
		"secret revoked": revoked.Token,
		"unknown":        "mtk_not-a-real-token",
		"empty":          "",
	} {
		if _, err := sessions.AuthenticateSession(ctx, token); !errors.Is(err, models.ErrInvalidSession) {
			t.Errorf("%s: err = %v, want ErrInvalidSession", name, err)
		}
	}
}

func TestCreateSessionRejectsBadRef(t *testing.T) {
	pool := newTestPool(t)
	sessions := services.NewSessions(pool, testSettings(time.Minute))
	_, err := sessions.CreateSession(context.Background(), mustPartner(t, pool, tenancymodels.EnvironmentSandbox), "someone@example.com")
	if !errors.Is(err, models.ErrInvalidPartnerUserRef) {
		t.Fatalf("err = %v, want ErrInvalidPartnerUserRef", err)
	}
}
