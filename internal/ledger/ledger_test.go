package ledger_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/ledger"
	"github.com/Mobtale/mobtale-backend/internal/ledger/posting"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
)

// These tests need a real Postgres. Set MOBTALE_TEST_DATABASE_URL to an empty
// database you are happy to wipe, e.g. the one from `make db-up`:
//
//	MOBTALE_TEST_DATABASE_URL=postgres://mobtale:mobtale@localhost:5432/mobtale_test?sslmode=disable
func setup(t *testing.T) (*ledger.Ledger, *pgxpool.Pool) {
	t.Helper()
	url := os.Getenv("MOBTALE_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("MOBTALE_TEST_DATABASE_URL not set; skipping database tests")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	// Fresh state per test. TRUNCATE is not blocked by the append-only triggers.
	if _, err := pool.Exec(ctx, `TRUNCATE ledger_entries, ledger_transactions, ledger_accounts RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}
	return ledger.New(pool), pool
}

func account(t *testing.T, l *ledger.Ledger, typ, owner string, allowNegative bool) int64 {
	t.Helper()
	a, err := l.EnsureAccount(context.Background(), typ, owner, "INR", allowNegative)
	if err != nil {
		t.Fatal(err)
	}
	return a.ID
}

func balance(t *testing.T, l *ledger.Ledger, id int64) int64 {
	t.Helper()
	b, err := l.Balance(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func mustPost(t *testing.T, l *ledger.Ledger, req ledger.PostRequest) ledger.PostResult {
	t.Helper()
	res, err := l.Post(context.Background(), req)
	if err != nil {
		t.Fatalf("post %s: %v", req.IdempotencyKey, err)
	}
	return res
}

// The full worked example from the design doc: Nykaa funds a campaign, a user
// completes a gig, then spends the credits in the coffee app.
func TestFullMoneyFlow(t *testing.T) {
	l, _ := setup(t)
	brandCash := account(t, l, ledger.AccountBrandCash, "brand_nykaa", true)
	budget := account(t, l, ledger.AccountCampaignBudget, "cmp_1", false)
	user := account(t, l, ledger.AccountUserCredits, "pub_coffee:user_abc", false)
	payable := account(t, l, ledger.AccountPublisherPayable, "pub_coffee", false)
	redeemed := account(t, l, ledger.AccountRedeemedCredits, "pub_coffee", false)
	revenue := account(t, l, ledger.AccountMobtaleRevenue, "mobtale", false)

	fund, _ := posting.FundCampaign(brandCash, budget, 50_000) // Rs 500
	mustPost(t, l, ledger.PostRequest{Kind: "campaign_funded", IdempotencyKey: "fund:cmp_1:1", Entries: fund})

	split, _ := posting.SplitEngagement(1000, 400, 5000) // Rs 10: Rs 4 user, Rs 3 publisher, Rs 3 Mobtale
	eng, _ := posting.VerifiedEngagement(posting.EngagementAccounts{
		CampaignBudget: budget, UserCredits: user, PublisherPayable: payable, MobtaleRevenue: revenue,
	}, split)
	mustPost(t, l, ledger.PostRequest{Kind: "engagement_verified", IdempotencyKey: "complete:eng_1", Entries: eng})

	red, _ := posting.RedeemCredits(user, redeemed, 400)
	mustPost(t, l, ledger.PostRequest{Kind: "redemption_confirmed", IdempotencyKey: "redeem:pub_coffee:ord_1", Entries: red})

	want := map[int64]int64{brandCash: -50_000, budget: 49_000, user: 0, payable: 300, redeemed: 400, revenue: 300}
	for id, w := range want {
		if got := balance(t, l, id); got != w {
			t.Errorf("account %d: balance %d, want %d", id, got, w)
		}
	}
	issues, err := l.CheckIntegrity(context.Background())
	if err != nil || len(issues) != 0 {
		t.Fatalf("integrity: %v %v", issues, err)
	}
}

func TestRejectsInvalidRequests(t *testing.T) {
	l, _ := setup(t)
	a := account(t, l, ledger.AccountBrandCash, "b", true)
	b := account(t, l, ledger.AccountCampaignBudget, "c", false)

	cases := []struct {
		req  ledger.PostRequest
		want error
	}{
		{ledger.PostRequest{Kind: "x", IdempotencyKey: "", Entries: []ledger.Entry{{AccountID: a, Amount: -1}, {AccountID: b, Amount: 1}}}, ledger.ErrMissingKey},
		{ledger.PostRequest{Kind: "x", IdempotencyKey: "k1"}, ledger.ErrNoEntries},
		{ledger.PostRequest{Kind: "x", IdempotencyKey: "k2", Entries: []ledger.Entry{{AccountID: a, Amount: -2}, {AccountID: b, Amount: 1}}}, ledger.ErrUnbalanced},
		{ledger.PostRequest{Kind: "x", IdempotencyKey: "k3", Entries: []ledger.Entry{{AccountID: a, Amount: -1}, {AccountID: 999999, Amount: 1}}}, ledger.ErrAccountNotFound},
	}
	for _, c := range cases {
		if _, err := l.Post(context.Background(), c.req); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.req.IdempotencyKey, err, c.want)
		}
	}
}

func TestIdempotentReplay(t *testing.T) {
	l, _ := setup(t)
	cash := account(t, l, ledger.AccountBrandCash, "b", true)
	budget := account(t, l, ledger.AccountCampaignBudget, "c", false)
	entries, _ := posting.FundCampaign(cash, budget, 1000)

	first := mustPost(t, l, ledger.PostRequest{Kind: "fund", IdempotencyKey: "fund:c:1", Entries: entries})
	second := mustPost(t, l, ledger.PostRequest{Kind: "fund", IdempotencyKey: "fund:c:1", Entries: entries})

	if first.Replayed || !second.Replayed || first.TransactionID != second.TransactionID {
		t.Fatalf("unexpected results: %+v %+v", first, second)
	}
	if got := balance(t, l, budget); got != 1000 {
		t.Fatalf("budget %d, want 1000 (money moved twice?)", got)
	}
}

func TestIdempotencyConflict(t *testing.T) {
	l, _ := setup(t)
	cash := account(t, l, ledger.AccountBrandCash, "b", true)
	budget := account(t, l, ledger.AccountCampaignBudget, "c", false)
	e1, _ := posting.FundCampaign(cash, budget, 1000)
	e2, _ := posting.FundCampaign(cash, budget, 2000)

	mustPost(t, l, ledger.PostRequest{Kind: "fund", IdempotencyKey: "fund:c:1", Entries: e1})
	if _, err := l.Post(context.Background(), ledger.PostRequest{Kind: "fund", IdempotencyKey: "fund:c:1", Entries: e2}); !errors.Is(err, ledger.ErrIdempotencyConflict) {
		t.Fatalf("got %v, want ErrIdempotencyConflict", err)
	}
	if got := balance(t, l, budget); got != 1000 {
		t.Fatalf("budget %d, want 1000", got)
	}
}

func TestInsufficientFundsWritesNothing(t *testing.T) {
	l, pool := setup(t)
	user := account(t, l, ledger.AccountUserCredits, "u", false)
	redeemed := account(t, l, ledger.AccountRedeemedCredits, "p", false)
	entries, _ := posting.RedeemCredits(user, redeemed, 100)

	if _, err := l.Post(context.Background(), ledger.PostRequest{Kind: "redeem", IdempotencyKey: "r1", Entries: entries}); !errors.Is(err, ledger.ErrInsufficientFunds) {
		t.Fatalf("got %v, want ErrInsufficientFunds", err)
	}
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM ledger_transactions`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("%d transactions written, want 0", n)
	}
	// The key was not consumed, so a later valid attempt with it can succeed.
	cash := account(t, l, ledger.AccountBrandCash, "b", true)
	mustPost(t, l, ledger.PostRequest{Kind: "topup", IdempotencyKey: "t1", Entries: []ledger.Entry{{AccountID: cash, Amount: -100}, {AccountID: user, Amount: 100}}})
	mustPost(t, l, ledger.PostRequest{Kind: "redeem", IdempotencyKey: "r1", Entries: entries})
}

// 50 concurrent debits of 10 against a balance of 100: exactly 10 succeed and
// the balance ends at exactly 0, never below.
func TestConcurrentDebitsNeverOverdraw(t *testing.T) {
	l, _ := setup(t)
	cash := account(t, l, ledger.AccountBrandCash, "b", true)
	user := account(t, l, ledger.AccountUserCredits, "u", false)
	redeemed := account(t, l, ledger.AccountRedeemedCredits, "p", false)
	mustPost(t, l, ledger.PostRequest{Kind: "topup", IdempotencyKey: "topup", Entries: []ledger.Entry{{AccountID: cash, Amount: -100}, {AccountID: user, Amount: 100}}})

	var ok, insufficient atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			entries, _ := posting.RedeemCredits(user, redeemed, 10)
			_, err := l.Post(context.Background(), ledger.PostRequest{Kind: "redeem", IdempotencyKey: fmt.Sprintf("r:%d", i), Entries: entries})
			switch {
			case err == nil:
				ok.Add(1)
			case errors.Is(err, ledger.ErrInsufficientFunds):
				insufficient.Add(1)
			default:
				t.Errorf("unexpected error: %v", err)
			}
		}(i)
	}
	wg.Wait()

	if ok.Load() != 10 || insufficient.Load() != 40 {
		t.Fatalf("ok=%d insufficient=%d, want 10/40", ok.Load(), insufficient.Load())
	}
	if got := balance(t, l, user); got != 0 {
		t.Fatalf("balance %d, want 0", got)
	}
}

// 20 concurrent posts with the SAME key: money moves exactly once.
func TestConcurrentSameKeyMovesMoneyOnce(t *testing.T) {
	l, _ := setup(t)
	cash := account(t, l, ledger.AccountBrandCash, "b", true)
	budget := account(t, l, ledger.AccountCampaignBudget, "c", false)
	entries, _ := posting.FundCampaign(cash, budget, 500)

	var created, replayed atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := l.Post(context.Background(), ledger.PostRequest{Kind: "fund", IdempotencyKey: "same-key", Entries: entries})
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if res.Replayed {
				replayed.Add(1)
			} else {
				created.Add(1)
			}
		}()
	}
	wg.Wait()

	if created.Load() != 1 || replayed.Load() != 19 {
		t.Fatalf("created=%d replayed=%d, want 1/19", created.Load(), replayed.Load())
	}
	if got := balance(t, l, budget); got != 500 {
		t.Fatalf("budget %d, want 500", got)
	}
}

func TestLedgerIsAppendOnly(t *testing.T) {
	l, pool := setup(t)
	cash := account(t, l, ledger.AccountBrandCash, "b", true)
	budget := account(t, l, ledger.AccountCampaignBudget, "c", false)
	entries, _ := posting.FundCampaign(cash, budget, 1000)
	mustPost(t, l, ledger.PostRequest{Kind: "fund", IdempotencyKey: "f1", Entries: entries})

	if _, err := pool.Exec(context.Background(), `UPDATE ledger_entries SET amount = 1`); err == nil {
		t.Fatal("update on ledger_entries should be rejected")
	}
	if _, err := pool.Exec(context.Background(), `DELETE FROM ledger_transactions`); err == nil {
		t.Fatal("delete on ledger_transactions should be rejected")
	}
}

func TestReversal(t *testing.T) {
	l, _ := setup(t)
	cash := account(t, l, ledger.AccountBrandCash, "b", true)
	budget := account(t, l, ledger.AccountCampaignBudget, "c", false)
	entries, _ := posting.FundCampaign(cash, budget, 1000)
	mustPost(t, l, ledger.PostRequest{Kind: "fund", IdempotencyKey: "f1", Entries: entries})
	mustPost(t, l, ledger.PostRequest{Kind: "fund_reversed", IdempotencyKey: "reverse:f1", Entries: posting.Reverse(entries)})

	if b, c := balance(t, l, budget), balance(t, l, cash); b != 0 || c != 0 {
		t.Fatalf("after reversal budget=%d cash=%d, want 0/0", b, c)
	}
}
