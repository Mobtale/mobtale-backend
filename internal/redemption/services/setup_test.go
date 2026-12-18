package services_test

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
	"github.com/Mobtale/mobtale-backend/internal/redemption/services"
)

const testDatabaseURLEnv = "MOBTALE_TEST_DATABASE_URL"

var (
	testCaller   = models.Caller{PublisherID: "pub_rdm_test", Environment: "live"}
	testSettings = models.Settings{TTL: 15 * time.Minute, CreditValuePaise: 100}
)

// fakeUsers knows partner users by ref; their id is "pu_" plus the ref.
type fakeUsers map[string]bool

func (u fakeUsers) FindPartnerUserID(_ context.Context, _ models.Caller, ref string) (string, bool, error) {
	if ref == "" || strings.Contains(ref, "@") {
		return "", false, models.ErrInvalidPartnerUserRef
	}
	return "pu_" + ref, u[ref], nil
}

// fakeWallet keeps balances in memory; a spend applies only when its
// transaction commits, like the ledger.
type fakeWallet struct {
	mu       sync.Mutex
	balances map[string]int64
	spent    map[string]int64
}

func (w *fakeWallet) BalancePaise(_ context.Context, id string) (int64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.balances[id], nil
}

func (w *fakeWallet) Spend(_ context.Context, _ pgx.Tx, s models.Spend) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, done := w.spent[s.RedemptionID]; done {
		return nil
	}
	if w.balances[s.PartnerUserID] < s.AmountPaise {
		return models.ErrInsufficientCredits
	}
	w.balances[s.PartnerUserID] -= s.AmountPaise
	w.spent[s.RedemptionID] = s.AmountPaise
	return nil
}

// fakeNotices records the redemptions reported to the partner, or fails
// with failWith.
type fakeNotices struct {
	mu       sync.Mutex
	redeemed []string
	failWith error
}

func (n *fakeNotices) CreditsRedeemed(_ context.Context, _ pgx.Tx, r models.Redemption, _ time.Time) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.failWith != nil {
		return n.failWith
	}
	n.redeemed = append(n.redeemed, r.ID)
	return nil
}

type fixture struct {
	redemptions *services.Redemptions
	wallet      *fakeWallet
	notices     *fakeNotices
	pool        *pgxpool.Pool
}

// newFixture gives user "alice" a wallet of balancePaise. "bob" exists with
// an empty wallet; any other ref is a user the partner never sent.
func newFixture(t *testing.T, balancePaise int64) fixture {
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
	for _, sql := range []string{
		`DELETE FROM redemptions WHERE publisher_id = 'pub_rdm_test'`,
		`INSERT INTO publishers (id, name) VALUES ('pub_rdm_test', 'Shoply') ON CONFLICT DO NOTHING`,
		`INSERT INTO partner_users (id, publisher_id, environment, partner_user_ref)
		 VALUES ('pu_alice', 'pub_rdm_test', 'live', 'alice'), ('pu_bob', 'pub_rdm_test', 'live', 'bob') ON CONFLICT DO NOTHING`,
	} {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	wallet := &fakeWallet{balances: map[string]int64{"pu_alice": balancePaise}, spent: map[string]int64{}}
	notices := &fakeNotices{}
	return fixture{
		notices:     notices,
		redemptions: services.NewRedemptions(pool, fakeUsers{"alice": true, "bob": true}, wallet, notices, testSettings),
		wallet:      wallet,
		pool:        pool,
	}
}
