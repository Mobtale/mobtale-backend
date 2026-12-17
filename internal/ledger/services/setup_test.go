package services_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
)

const testDatabaseURLEnv = "MOBTALE_TEST_DATABASE_URL"

func newTestLedger(t *testing.T) (*services.Ledger, *pgxpool.Pool) {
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
	if _, err := pool.Exec(ctx, `TRUNCATE ledger_entries, ledger_transactions, ledger_accounts RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}
	return services.NewLedger(pool), pool
}

func mustAccount(t *testing.T, l *services.Ledger, accountType, ownerRef string, allowNegative bool) int64 {
	t.Helper()
	a, err := l.EnsureAccount(context.Background(), accountType, ownerRef, models.DefaultCurrency, allowNegative)
	if err != nil {
		t.Fatal(err)
	}
	return a.ID
}

func mustBalance(t *testing.T, l *services.Ledger, accountID int64) int64 {
	t.Helper()
	b, err := l.Balance(context.Background(), accountID)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func mustPost(t *testing.T, l *services.Ledger, req models.PostRequest) models.PostResult {
	t.Helper()
	res, err := l.Post(context.Background(), req)
	if err != nil {
		t.Fatalf("post %s: %v", req.IdempotencyKey, err)
	}
	return res
}
