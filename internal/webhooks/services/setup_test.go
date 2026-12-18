package services_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
	"github.com/Mobtale/mobtale-backend/internal/webhooks/services"
)

const (
	testDatabaseURLEnv = "MOBTALE_TEST_DATABASE_URL"
	testSigningKey     = "webhooks-services-test-signing-key-0123456789"
)

func testSettings() models.Settings {
	return models.Settings{
		SigningKey:            testSigningKey,
		Timeout:               2 * time.Second,
		MaxAttempts:           3,
		RetryBase:             time.Minute,
		RetryMax:              time.Hour,
		Lease:                 time.Minute,
		AllowInsecureURLs:     true,
		AllowPrivateAddresses: true,
	}
}

func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv(testDatabaseURLEnv)
	if url == "" {
		t.Skip(testDatabaseURLEnv + " not set")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, config.Database{URL: url, MaxConns: 10, MaxConnIdleTime: time.Minute, PingTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func newTestWebhooks(t *testing.T, sender models.Sender, settings models.Settings) (*services.Webhooks, *pgxpool.Pool) {
	t.Helper()
	pool := newTestPool(t)
	return services.NewWebhooks(pool, sender, settings), pool
}

// mustPublisher adds a publisher of this test's own, so its events are its alone.
func mustPublisher(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	id := "pub_whk_" + hex.EncodeToString(b)
	if _, err := pool.Exec(context.Background(), `INSERT INTO publishers (id, name) VALUES ($1, 'Webhook test')`, id); err != nil {
		t.Fatal(err)
	}
	// Leave nothing pending for a later run to send to an endpoint that is gone.
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(),
			`UPDATE webhook_events SET status = 'skipped', finished_at = now() WHERE publisher_id = $1 AND status = 'pending'`, id)
	})
	return id
}

// eventRow is how the outbox holds one of a test publisher's events.
type eventRow struct {
	ID            string
	Status        string
	Attempts      int
	LastStatus    *int
	NextAttemptAt time.Time
}

func publisherEvents(t *testing.T, pool *pgxpool.Pool, publisherID string) []eventRow {
	t.Helper()
	rows, err := pool.Query(context.Background(),
		`SELECT id, status, attempts, last_status_code, next_attempt_at FROM webhook_events WHERE publisher_id = $1 ORDER BY created_at, id`, publisherID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var events []eventRow
	for rows.Next() {
		var e eventRow
		if err := rows.Scan(&e.ID, &e.Status, &e.Attempts, &e.LastStatus, &e.NextAttemptAt); err != nil {
			t.Fatal(err)
		}
		events = append(events, e)
	}
	return events
}
