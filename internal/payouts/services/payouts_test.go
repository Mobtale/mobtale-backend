package services_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
	"github.com/Mobtale/mobtale-backend/internal/payouts/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
)

const testDatabaseURLEnv = "MOBTALE_TEST_DATABASE_URL"

func newTestPayouts(t *testing.T) (*services.Payouts, *ledgerservices.Ledger, *pgxpool.Pool) {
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
	l := ledgerservices.NewLedger(pool)
	return services.NewPayouts(pool, l, nil, models.Settings{PageSizeDefault: 2, PageSizeMax: 3}), l, pool
}

// owedPublisher adds a publisher of this test's own whose users redeemed
// redeemedPaise with it and whose revenue share is sharePaise, and returns it
// with its redeemed, payable and settlement accounts.
func owedPublisher(t *testing.T, l *ledgerservices.Ledger, pool *pgxpool.Pool, redeemedPaise, sharePaise int64) (publisherID string, redeemed, payable, settlement int64) {
	t.Helper()
	ctx := context.Background()
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	publisherID = "pub_pyo_" + hex.EncodeToString(b)
	if _, err := pool.Exec(ctx, `INSERT INTO publishers (id, name) VALUES ($1, 'Payout test')`, publisherID); err != nil {
		t.Fatal(err)
	}
	budget, err := l.EnsureAccount(ctx, ledgermodels.AccountCampaignBudget, "cmp_"+publisherID, "", true)
	if err != nil {
		t.Fatal(err)
	}
	p, err := l.EnsureAccount(ctx, ledgermodels.AccountPublisherPayable, publisherID, "", false)
	if err != nil {
		t.Fatal(err)
	}
	r, err := l.EnsureAccount(ctx, ledgermodels.AccountRedeemedCredits, publisherID, "", false)
	if err != nil {
		t.Fatal(err)
	}
	s, err := l.EnsureAccount(ctx, ledgermodels.AccountSettlement, publisherID, "", false)
	if err != nil {
		t.Fatal(err)
	}
	entries := []ledgermodels.Entry{{AccountID: budget.ID, Amount: -(redeemedPaise + sharePaise)}}
	if redeemedPaise > 0 {
		entries = append(entries, ledgermodels.Entry{AccountID: r.ID, Amount: redeemedPaise})
	}
	if sharePaise > 0 {
		entries = append(entries, ledgermodels.Entry{AccountID: p.ID, Amount: sharePaise})
	}
	_, err = l.Post(ctx, ledgermodels.PostRequest{Kind: "test_owed", IdempotencyKey: "owed:" + publisherID, Entries: entries})
	if err != nil {
		t.Fatal(err)
	}
	return publisherID, r.ID, p.ID, s.ID
}

func balanceOf(t *testing.T, l *ledgerservices.Ledger, accountID int64) int64 {
	t.Helper()
	b, err := l.Balance(context.Background(), accountID)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestPayOutMovesPayableToSettlementOnce(t *testing.T) {
	s, l, pool := newTestPayouts(t)
	ctx := context.Background()
	pub, redeemed, payable, settlement := owedPublisher(t, l, pool, 1000, 4000)

	first, err := s.PayOut(ctx, pub, "UTR-1", 3000, time.Now())
	if err != nil || first.Replayed || first.OwedPaise != 2000 {
		t.Fatalf("pay out: %+v, %v", first, err)
	}
	again, err := s.PayOut(ctx, pub, "UTR-1", 3000, time.Now())
	if err != nil || !again.Replayed || again.ID != first.ID || !again.CreatedAt.Equal(first.CreatedAt) {
		t.Fatalf("replay: %+v, %v; want the first payout back", again, err)
	}
	if balanceOf(t, l, redeemed) != 0 || balanceOf(t, l, payable) != 2000 || balanceOf(t, l, settlement) != 3000 {
		t.Fatalf("redeemed %d, payable %d, settlement %d; want redeemed taken first: 0, 2000, 3000",
			balanceOf(t, l, redeemed), balanceOf(t, l, payable), balanceOf(t, l, settlement))
	}
	if _, err := s.PayOut(ctx, pub, "UTR-1", 1000, time.Now()); !errors.Is(err, models.ErrPayoutRefReused) {
		t.Fatalf("same ref, other amount: %v", err)
	}

	owed, err := s.Payable(ctx, pub)
	if err != nil || owed.OwedPaise != 2000 || owed.RevenueSharePaise != 2000 || owed.RedeemedPaise != 0 || owed.PaidOutPaise != 3000 {
		t.Fatalf("payable: %+v, %v", owed, err)
	}
}

func TestPayOutBeyondWhatIsOwedRecordsNothing(t *testing.T) {
	s, l, pool := newTestPayouts(t)
	ctx := context.Background()
	pub, _, payable, _ := owedPublisher(t, l, pool, 400, 600)

	if _, err := s.PayOut(ctx, pub, "UTR-big", 1001, time.Now()); !errors.Is(err, models.ErrExceedsPayable) {
		t.Fatalf("err = %v; want ErrExceedsPayable", err)
	}
	owed, err := s.Payable(ctx, pub)
	if err != nil || owed.PaidOutPaise != 0 || owed.OwedPaise != 1000 || balanceOf(t, l, payable) != 600 {
		t.Fatalf("after refused payout: %+v, %v, payable %d", owed, err, balanceOf(t, l, payable))
	}
	if _, err := s.PayOut(ctx, pub, "UTR-big", 1000, time.Now()); err != nil {
		t.Fatalf("the refused ref should be free to use: %v", err)
	}
}

func TestPayOutToAnUnknownPublisherIsNotFound(t *testing.T) {
	s, _, _ := newTestPayouts(t)
	ctx := context.Background()
	if _, err := s.PayOut(ctx, "pub_missing", "UTR-1", 100, time.Now()); !errors.Is(err, models.ErrPublisherNotFound) {
		t.Fatalf("pay out: %v", err)
	}
	if _, err := s.Payable(ctx, "pub_missing"); !errors.Is(err, models.ErrPublisherNotFound) {
		t.Fatalf("payable: %v", err)
	}
}

func TestConcurrentPayoutsNeverOverpay(t *testing.T) {
	s, l, pool := newTestPayouts(t)
	pub, redeemed, payable, settlement := owedPublisher(t, l, pool, 2500, 2500)

	var wg sync.WaitGroup
	errs := make([]error, 10)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ref := "UTR-c" + string(rune('a'+i))
			_, errs[i] = s.PayOut(context.Background(), pub, ref, 1000, time.Now())
		}()
	}
	wg.Wait()
	var paid int
	for _, err := range errs {
		switch {
		case err == nil:
			paid++
		case !errors.Is(err, models.ErrExceedsPayable):
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if paid != 5 || balanceOf(t, l, redeemed) != 0 || balanceOf(t, l, payable) != 0 || balanceOf(t, l, settlement) != 5000 {
		t.Fatalf("paid %d, payable %d, settlement %d; want 5, 0, 5000", paid, balanceOf(t, l, payable), balanceOf(t, l, settlement))
	}
}

func TestConcurrentRetriesOfOnePayoutPayOnce(t *testing.T) {
	s, l, pool := newTestPayouts(t)
	pub, _, _, settlement := owedPublisher(t, l, pool, 0, 5000)

	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = s.PayOut(context.Background(), pub, "UTR-same", 2000, time.Now())
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatalf("retry: %v", err)
		}
	}
	if balanceOf(t, l, settlement) != 2000 {
		t.Fatalf("settlement %d; want 2000", balanceOf(t, l, settlement))
	}
}
