package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/posting"
)

func TestFindAccountDoesNotCreateIt(t *testing.T) {
	l, _ := newTestLedger(t)
	ctx := context.Background()
	if _, err := l.FindAccount(ctx, models.AccountUserCredits, "pu_missing"); !errors.Is(err, models.ErrAccountNotFound) {
		t.Fatalf("missing account: %v", err)
	}
	id := mustAccount(t, l, models.AccountUserCredits, "pu_1", false)
	found, err := l.FindAccount(ctx, models.AccountUserCredits, "pu_1")
	if err != nil || found.ID != id {
		t.Fatalf("found %+v, %v; want id %d", found, err, id)
	}
}

func TestAccountHistoryPagesNewestFirst(t *testing.T) {
	l, _ := newTestLedger(t)
	ctx := context.Background()
	funding := mustAccount(t, l, models.AccountSandboxFunding, "pub_1", true)
	user := mustAccount(t, l, models.AccountUserCredits, "pu_1", false)
	for i, key := range []string{"a", "b", "c"} {
		entries, err := posting.SandboxEngagement(funding, user, int64(100*(i+1)))
		if err != nil {
			t.Fatal(err)
		}
		mustPost(t, l, models.PostRequest{Kind: "sandbox_engagement", IdempotencyKey: key, Entries: entries, Metadata: map[string]any{"n": i}})
	}
	first, err := l.AccountHistory(ctx, user, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 2 || first[0].Amount != 300 || first[1].Amount != 200 || first[0].Kind != "sandbox_engagement" || first[0].Metadata["n"] != 2.0 {
		t.Fatalf("first page %+v", first)
	}
	rest, err := l.AccountHistory(ctx, user, first[1].EntryID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(rest) != 1 || rest[0].Amount != 100 {
		t.Fatalf("second page %+v", rest)
	}
}

func TestEnsureAccountInTxCommitsWithTheCaller(t *testing.T) {
	l, pool := newTestLedger(t)
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	a, err := l.EnsureAccountInTx(ctx, tx, models.AccountUserCredits, "pu_tx", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := l.FindAccount(ctx, models.AccountUserCredits, "pu_tx"); !errors.Is(err, models.ErrAccountNotFound) {
		t.Fatalf("rolled back account still there: %v", err)
	}
	if a.ID == 0 || a.Currency != models.DefaultCurrency {
		t.Fatalf("account %+v", a)
	}
}
