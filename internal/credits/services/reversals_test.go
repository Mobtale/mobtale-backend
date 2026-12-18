package services_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	"github.com/Mobtale/mobtale-backend/internal/credits/services"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
)

// paidEngagement pays eng_r a 2000 paise price with a 5 credit reward and
// returns the accounts it touched.
func paidEngagement(t *testing.T, c *services.Credits, l *ledgerservices.Ledger, pool *pgxpool.Pool) (budget, wallet, publisher, mobtale int64) {
	t.Helper()
	budget = fundedBudget(t, l, "cmp_r", 10_000)
	p := models.EngagementPayment{
		EngagementID: "eng_r", CampaignID: "cmp_r", BrandName: "Acme", BudgetAccountID: budget,
		PartnerUserID: "pu_r", PublisherID: "pub_r", Environment: "live", PricePaise: 2000, RewardCredits: 5,
	}
	if _, err := issue(t, c, pool, p); err != nil {
		t.Fatal(err)
	}
	wallet = mustLedgerAccount(t, l, ledgermodels.AccountUserCredits, "pu_r", false).ID
	publisher = mustLedgerAccount(t, l, ledgermodels.AccountPublisherPayable, "pub_r", false).ID
	mobtale = mustLedgerAccount(t, l, ledgermodels.AccountMobtaleRevenue, models.MobtaleOwnerRef, false).ID
	return budget, wallet, publisher, mobtale
}

func reverse(r *services.Reversals, pool *pgxpool.Pool, engagementID string) (int64, error) {
	var credits int64
	err := pgx.BeginFunc(context.Background(), pool, func(tx pgx.Tx) error {
		var err error
		credits, err = r.ReverseEngagement(context.Background(), tx, models.EngagementReversal{
			EngagementID: engagementID, PartnerUserID: "pu_r", Reason: "fraud",
		})
		return err
	})
	return credits, err
}

// advisoryLocks holds a real per-wallet lock, the way redemption's does.
type advisoryLocks struct{}

func (advisoryLocks) LockWallet(ctx context.Context, tx pgx.Tx, partnerUserID string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, partnerUserID)
	return err
}

func balance(t *testing.T, l *ledgerservices.Ledger, accountID int64) int64 {
	t.Helper()
	b, err := l.Balance(context.Background(), accountID)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestReversalPutsEveryShareBackOnce(t *testing.T) {
	c, l, pool := newTestCredits(t, nil)
	budget, wallet, publisher, mobtale := paidEngagement(t, c, l, pool)
	locks := &fakeLocks{}
	r := services.NewReversals(l, testSettings, fixedReservations(0), locks)

	for range 2 {
		credits, err := reverse(r, pool, "eng_r")
		if err != nil || credits != 5 {
			t.Fatalf("reverse = %d, %v; want 5 credits", credits, err)
		}
	}
	if b := balance(t, l, budget); b != 10_000 {
		t.Errorf("budget = %d, want the whole 10000 back", b)
	}
	for name, id := range map[string]int64{"wallet": wallet, "publisher": publisher, "mobtale": mobtale} {
		if b := balance(t, l, id); b != 0 {
			t.Errorf("%s = %d, want 0", name, b)
		}
	}
	if len(locks.locked) != 2 || locks.locked[0] != "pu_r" {
		t.Errorf("locked = %v; want the user's wallet each time", locks.locked)
	}
	var reversals int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM ledger_transactions WHERE kind = $1`, models.LedgerKindReversal).Scan(&reversals); err != nil || reversals != 1 {
		t.Fatalf("reversal transactions = %d, %v; want 1", reversals, err)
	}
}

func TestReversalLeavesReservedCreditsAlone(t *testing.T) {
	c, l, pool := newTestCredits(t, nil)
	_, wallet, _, _ := paidEngagement(t, c, l, pool)
	r := services.NewReversals(l, testSettings, fixedReservations(100), &fakeLocks{})

	if _, err := reverse(r, pool, "eng_r"); !errors.Is(err, models.ErrInsufficientCredits) {
		t.Fatalf("err = %v; want ErrInsufficientCredits", err)
	}
	if b := balance(t, l, wallet); b != 500 {
		t.Fatalf("wallet = %d; want 500, nothing taken", b)
	}
}

func TestReversalAfterThePublisherWasPaidOutIsRefused(t *testing.T) {
	c, l, pool := newTestCredits(t, nil)
	_, wallet, publisher, _ := paidEngagement(t, c, l, pool)
	settlement := mustLedgerAccount(t, l, ledgermodels.AccountSettlement, "pub_r", true)
	moveCredits(t, l, "payout", "payout:1", publisher, settlement.ID, balance(t, l, publisher))
	r := services.NewReversals(l, testSettings, fixedReservations(0), &fakeLocks{})

	if _, err := reverse(r, pool, "eng_r"); !errors.Is(err, models.ErrReversalNotCovered) {
		t.Fatalf("err = %v; want ErrReversalNotCovered", err)
	}
	if b := balance(t, l, wallet); b != 500 {
		t.Fatalf("wallet = %d; want 500, nothing written", b)
	}
}

func TestReversingAnUnpaidEngagementIsRefused(t *testing.T) {
	_, l, pool := newTestCredits(t, nil)
	r := services.NewReversals(l, testSettings, fixedReservations(0), &fakeLocks{})
	if _, err := reverse(r, pool, "eng_none"); !errors.Is(err, models.ErrEngagementNotPaid) {
		t.Fatalf("err = %v; want ErrEngagementNotPaid", err)
	}
}

func TestConcurrentReversalsPostOnce(t *testing.T) {
	c, l, pool := newTestCredits(t, nil)
	budget, wallet, _, _ := paidEngagement(t, c, l, pool)
	r := services.NewReversals(l, testSettings, fixedReservations(0), advisoryLocks{})

	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = reverse(r, pool, "eng_r")
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatalf("concurrent reverse: %v", err)
		}
	}
	if balance(t, l, wallet) != 0 || balance(t, l, budget) != 10_000 {
		t.Fatalf("wallet %d, budget %d; want 0 and 10000", balance(t, l, wallet), balance(t, l, budget))
	}
}
