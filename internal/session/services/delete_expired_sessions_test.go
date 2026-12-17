package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/session/services"
	tenancymodels "github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestDeleteExpiredSessionsKeepsLiveAndRecentOnes(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	partner := mustPartner(t, pool, tenancymodels.EnvironmentSandbox)

	short := services.NewSessions(pool, testSettings(time.Millisecond))
	var expiredIDs []string
	for _, ref := range []string{"e1", "e2", "e3"} {
		issued, err := short.CreateSession(ctx, partner, ref)
		if err != nil {
			t.Fatal(err)
		}
		expiredIDs = append(expiredIDs, issued.SessionID)
	}
	live, err := services.NewSessions(pool, testSettings(time.Hour)).CreateSession(ctx, partner, "live")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)

	// A long retention keeps sessions that only just expired.
	if _, err := short.DeleteExpiredSessions(ctx, time.Hour, 2); err != nil {
		t.Fatal(err)
	}
	if !sessionExists(t, pool, expiredIDs[0]) {
		t.Fatal("a session expired for less than the retention was deleted")
	}

	// Batch of 2 must still clear all 3, over more than one pass.
	deleted, err := short.DeleteExpiredSessions(ctx, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if deleted < len(expiredIDs) {
		t.Fatalf("deleted %d, want at least %d", deleted, len(expiredIDs))
	}
	for _, id := range expiredIDs {
		if sessionExists(t, pool, id) {
			t.Fatalf("expired session %s was kept", id)
		}
	}
	if !sessionExists(t, pool, live.SessionID) {
		t.Fatal("a live session was deleted")
	}
	var users int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM partner_users WHERE publisher_id = $1`, partner.PublisherID).Scan(&users); err != nil {
		t.Fatal(err)
	}
	if users != 4 {
		t.Fatalf("partner users = %d, want all 4 kept", users)
	}
}

func sessionExists(t *testing.T, pool *pgxpool.Pool, id string) bool {
	t.Helper()
	var exists bool
	if err := pool.QueryRow(context.Background(), `SELECT EXISTS (SELECT 1 FROM sdk_sessions WHERE id = $1)`, id).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	return exists
}
