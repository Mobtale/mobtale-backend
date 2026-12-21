package services_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
	"github.com/Mobtale/mobtale-backend/internal/support/models"
	"github.com/Mobtale/mobtale-backend/internal/support/services"
)

const testDatabaseURLEnv = "MOBTALE_TEST_DATABASE_URL"

// recordingNotifier keeps every change it was told about.
type recordingNotifier struct {
	changes []models.TicketChange
}

func (r *recordingNotifier) TicketChanged(_ context.Context, _ pgx.Tx, c models.TicketChange) error {
	r.changes = append(r.changes, c)
	return nil
}

func newTestSupport(t *testing.T) (*services.Support, *recordingNotifier) {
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
	notifier := &recordingNotifier{}
	return services.NewSupport(pool, notifier, models.Settings{PageSizeDefault: 2, PageSizeMax: 3}), notifier
}

func uniqueID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b)
}
