package services_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
)

const (
	testDatabaseURLEnv  = "MOBTALE_TEST_DATABASE_URL"
	testBootstrapToken  = "admin-test-bootstrap-token"
	testPageSizeDefault = 2
	testPageSizeMax     = 3
)

func newTestAdmin(t *testing.T) (*services.Admin, *pgxpool.Pool) {
	t.Helper()
	url := os.Getenv(testDatabaseURLEnv)
	if url == "" {
		t.Skip(testDatabaseURLEnv + " not set")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, config.Database{URL: url, MaxConns: 20, MaxConnIdleTime: time.Minute, PingTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return services.NewAdmin(pool, models.Settings{
		BootstrapToken: testBootstrapToken, PageSizeDefault: testPageSizeDefault, PageSizeMax: testPageSizeMax,
		SessionTTL: time.Hour, InviteTTL: time.Hour, SignInMaxFailures: 3, SignInLockout: time.Minute,
		PasswordCost: bcrypt.MinCost,
	}), pool
}

// newTenant adds a brand or publisher row of this test's own and returns its id.
func newTenant(t *testing.T, pool *pgxpool.Pool, table, prefix string) string {
	t.Helper()
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	id := prefix + hex.EncodeToString(b)
	if _, err := pool.Exec(context.Background(), `INSERT INTO `+table+` (id, name) VALUES ($1, 'Admin test')`, id); err != nil {
		t.Fatal(err)
	}
	return id
}

// clearStops clears any active emergency stop now and when the test ends,
// since a stop left active would empty every later ad request.
func clearStops(t *testing.T, admin *services.Admin) {
	t.Helper()
	clear := func() {
		if _, err := admin.ClearEmergencyStop(context.Background(), "test-cleanup", time.Now()); err != nil {
			t.Error(err)
		}
	}
	clear()
	t.Cleanup(clear)
}
