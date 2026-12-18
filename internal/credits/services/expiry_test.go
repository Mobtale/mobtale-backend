package services_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	"github.com/Mobtale/mobtale-backend/internal/credits/services"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
)

const testExpireAfter = 30 * 24 * time.Hour

type fakeScopes map[string]models.WalletScope

func (f fakeScopes) WalletScope(_ context.Context, partnerUserID string) (models.WalletScope, error) {
	s, ok := f[partnerUserID]
	if !ok {
		return models.WalletScope{}, errors.New("no such user")
	}
	return s, nil
}

type fakeLocks struct {
	mu     sync.Mutex
	locked []string
}

func (f *fakeLocks) LockWallet(_ context.Context, _ pgx.Tx, partnerUserID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.locked = append(f.locked, partnerUserID)
	return nil
}

// moveCredits posts amount from one account to another under a kind.
func moveCredits(t *testing.T, l *ledgerservices.Ledger, kind, key string, from, to, amount int64) {
	t.Helper()
	_, err := l.Post(context.Background(), ledgermodels.PostRequest{Kind: kind, IdempotencyKey: key,
		Entries: []ledgermodels.Entry{{AccountID: from, Amount: -amount}, {AccountID: to, Amount: amount}}})
	if err != nil {
		t.Fatal(err)
	}
}

func mustLedgerAccount(t *testing.T, l *ledgerservices.Ledger, accountType, owner string, allowNegative bool) ledgermodels.Account {
	t.Helper()
	a, err := l.EnsureAccount(context.Background(), accountType, owner, "", allowNegative)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func expirySettings(after time.Duration) models.Settings {
	s := testSettings
	s.ExpireAfter = after
	return s
}

func TestExpiryTakesOnlyOldUnspentUnreservedCredits(t *testing.T) {
	_, l, pool := newTestCredits(t, nil)
	ctx := context.Background()
	funding := mustLedgerAccount(t, l, ledgermodels.AccountSandboxFunding, "pub_seed", true)
	wallet := mustLedgerAccount(t, l, ledgermodels.AccountUserCredits, "pu_live", false)
	redeemed := mustLedgerAccount(t, l, ledgermodels.AccountRedeemedCredits, "pub_live", false)
	moveCredits(t, l, models.LedgerKindEngagement, "earn-1", funding.ID, wallet.ID, 1000)
	moveCredits(t, l, models.LedgerKindRedeem, "spend-1", wallet.ID, redeemed.ID, 300)

	locks := &fakeLocks{}
	scopes := fakeScopes{"pu_live": {PublisherID: "pub_live", Environment: "live"}}
	expiry := services.NewExpiry(pool, l, expirySettings(testExpireAfter), fixedReservations(200), scopes, locks)
	later := time.Now().Add(testExpireAfter + time.Hour)

	counts, err := expiry.ExpireDue(ctx, later, 1)
	if err != nil || counts != (models.ExpiryCounts{Wallets: 1, ExpiredPaise: 500}) {
		t.Fatalf("first run %+v, %v", counts, err)
	}
	if len(locks.locked) != 1 || locks.locked[0] != "pu_live" {
		t.Fatalf("locked %v", locks.locked)
	}
	if got := mustBalanceOf(t, l, wallet.ID); got != 200 {
		t.Fatalf("wallet %d, want the 200 still reserved", got)
	}
	kept, err := l.FindAccount(ctx, ledgermodels.AccountMobtaleRevenue, models.MobtaleOwnerRef)
	if err != nil || kept.Balance != 500 {
		t.Fatalf("Mobtale revenue account %+v, %v", kept, err)
	}

	again, err := expiry.ExpireDue(ctx, later, 1)
	if err != nil || again != (models.ExpiryCounts{}) {
		t.Fatalf("second run %+v, %v", again, err)
	}

	credits := services.NewCredits(l, testSettings, fixedReservations(200))
	page, err := credits.Transactions(ctx, "pu_live", "", 0)
	if err != nil || len(page.Items) != 3 || page.Items[0].Type != models.TransactionExpired || page.Items[0].AmountCredits != -5 {
		t.Fatalf("history %+v, %v", page.Items, err)
	}
}

func TestExpiryKeepsNewCreditsAndReturnsSandboxCreditsToFunding(t *testing.T) {
	_, l, pool := newTestCredits(t, nil)
	ctx := context.Background()
	funding := mustLedgerAccount(t, l, ledgermodels.AccountSandboxFunding, "pub_sbx", true)
	wallet := mustLedgerAccount(t, l, ledgermodels.AccountUserCredits, "pu_sbx", false)
	moveCredits(t, l, models.LedgerKindSandboxEngagement, "earn-sbx", funding.ID, wallet.ID, 700)
	scopes := fakeScopes{"pu_sbx": {PublisherID: "pub_sbx", Environment: models.EnvironmentSandbox}}

	off := services.NewExpiry(pool, l, expirySettings(0), fixedReservations(0), scopes, &fakeLocks{})
	if counts, err := off.ExpireDue(ctx, time.Now().Add(10*testExpireAfter), 10); err != nil || counts != (models.ExpiryCounts{}) {
		t.Fatalf("expiry off: %+v, %v", counts, err)
	}
	expiry := services.NewExpiry(pool, l, expirySettings(testExpireAfter), fixedReservations(0), scopes, &fakeLocks{})
	if counts, err := expiry.ExpireDue(ctx, time.Now().Add(time.Hour), 10); err != nil || counts != (models.ExpiryCounts{}) {
		t.Fatalf("credits earned an hour ago expired: %+v, %v", counts, err)
	}
	counts, err := expiry.ExpireDue(ctx, time.Now().Add(testExpireAfter+time.Hour), 10)
	if err != nil || counts != (models.ExpiryCounts{Wallets: 1, ExpiredPaise: 700}) {
		t.Fatalf("expire sandbox %+v, %v", counts, err)
	}
	if got := mustBalanceOf(t, l, funding.ID); got != 0 {
		t.Fatalf("sandbox funding %d, want 0", got)
	}
}

func TestOneWalletsFailureDoesNotStopTheOthers(t *testing.T) {
	_, l, pool := newTestCredits(t, nil)
	ctx := context.Background()
	funding := mustLedgerAccount(t, l, ledgermodels.AccountSandboxFunding, "pub_seed", true)
	unknown := mustLedgerAccount(t, l, ledgermodels.AccountUserCredits, "pu_unknown", false)
	known := mustLedgerAccount(t, l, ledgermodels.AccountUserCredits, "pu_known", false)
	moveCredits(t, l, models.LedgerKindEngagement, "earn-a", funding.ID, unknown.ID, 100)
	moveCredits(t, l, models.LedgerKindEngagement, "earn-b", funding.ID, known.ID, 100)
	scopes := fakeScopes{"pu_known": {PublisherID: "pub_known", Environment: "live"}}

	expiry := services.NewExpiry(pool, l, expirySettings(testExpireAfter), fixedReservations(0), scopes, &fakeLocks{})
	counts, err := expiry.ExpireDue(ctx, time.Now().Add(testExpireAfter+time.Hour), 1)
	if err == nil || counts != (models.ExpiryCounts{Wallets: 1, ExpiredPaise: 100}) {
		t.Fatalf("got %+v, %v", counts, err)
	}
	if got := mustBalanceOf(t, l, unknown.ID); got != 100 {
		t.Fatalf("failed wallet %d, want it untouched", got)
	}
}

func mustBalanceOf(t *testing.T, l *ledgerservices.Ledger, accountID int64) int64 {
	t.Helper()
	b, err := l.Balance(context.Background(), accountID)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
