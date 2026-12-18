package services_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	"github.com/Mobtale/mobtale-backend/internal/credits/services"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerposting "github.com/Mobtale/mobtale-backend/internal/ledger/posting"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
)

const testDatabaseURLEnv = "MOBTALE_TEST_DATABASE_URL"

var testSettings = models.Settings{
	CreditValuePaise: 100, CreditName: "Coins", PublisherShareBasisPoints: 5000,
	PageSizeDefault: 20, PageSizeMax: 100,
}

type fixedReservations int64

func (r fixedReservations) ReservedPaise(context.Context, string) (int64, error) {
	return int64(r), nil
}

func newTestCredits(t *testing.T, reservations models.Reservations) (*services.Credits, *ledgerservices.Ledger, *pgxpool.Pool) {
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
	if _, err := pool.Exec(ctx, `TRUNCATE ledger_entries, ledger_transactions, ledger_accounts RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}
	l := ledgerservices.NewLedger(pool)
	return services.NewCredits(l, testSettings, reservations), l, pool
}

// fundedBudget returns a campaign budget account holding amount paise.
func fundedBudget(t *testing.T, l *ledgerservices.Ledger, campaignID string, amount int64) int64 {
	t.Helper()
	ctx := context.Background()
	cash, err := l.EnsureAccount(ctx, ledgermodels.AccountBrandCash, "brand_1", "", true)
	if err != nil {
		t.Fatal(err)
	}
	budget, err := l.EnsureAccount(ctx, ledgermodels.AccountCampaignBudget, campaignID, "", false)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := ledgerposting.FundCampaign(cash.ID, budget.ID, amount)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Post(ctx, ledgermodels.PostRequest{Kind: "fund_campaign", IdempotencyKey: "fund:" + campaignID, Entries: entries}); err != nil {
		t.Fatal(err)
	}
	return budget.ID
}
