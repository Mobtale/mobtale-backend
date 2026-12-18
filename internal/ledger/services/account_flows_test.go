package services_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

func TestAccountFlowsSumCreditsBeforeATimeAndAllDebits(t *testing.T) {
	l, pool := newTestLedger(t)
	ctx := context.Background()
	suffix := time.Now().UnixNano()
	funding := mustAccount(t, l, models.AccountSandboxFunding, fmt.Sprint("pub_flows_", suffix), true)
	wallet := mustAccount(t, l, models.AccountUserCredits, fmt.Sprint("pu_flows_", suffix), false)
	key := func(n int) string { return fmt.Sprint("flows:", suffix, ":", n) }

	mustPost(t, l, models.PostRequest{Kind: "earn", IdempotencyKey: key(1), Entries: []models.Entry{{AccountID: funding, Amount: -500}, {AccountID: wallet, Amount: 500}}})
	between := time.Now()
	mustPost(t, l, models.PostRequest{Kind: "earn", IdempotencyKey: key(2), Entries: []models.Entry{{AccountID: funding, Amount: -200}, {AccountID: wallet, Amount: 200}}})
	mustPost(t, l, models.PostRequest{Kind: "spend", IdempotencyKey: key(3), Entries: []models.Entry{{AccountID: wallet, Amount: -300}, {AccountID: funding, Amount: 300}}})

	var flows models.AccountFlows
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var err error
		flows, err = l.AccountFlowsInTx(ctx, tx, wallet, between)
		return err
	})
	if err != nil || flows != (models.AccountFlows{CreditedBefore: 500, DebitedTotal: 300}) {
		t.Fatalf("flows %+v, err %v", flows, err)
	}
}

func TestAccountsCreditedBeforeListsFundedAccountsByID(t *testing.T) {
	l, _ := newTestLedger(t)
	ctx := context.Background()
	suffix := time.Now().UnixNano()
	funding := mustAccount(t, l, models.AccountSandboxFunding, fmt.Sprint("pub_listed_", suffix), true)
	first := mustAccount(t, l, models.AccountUserCredits, fmt.Sprint("pu_listed_a_", suffix), false)
	second := mustAccount(t, l, models.AccountUserCredits, fmt.Sprint("pu_listed_b_", suffix), false)
	empty := mustAccount(t, l, models.AccountUserCredits, fmt.Sprint("pu_listed_c_", suffix), false)
	for i, id := range []int64{first, second} {
		mustPost(t, l, models.PostRequest{Kind: "earn", IdempotencyKey: fmt.Sprint("listed:", suffix, ":", i), Entries: []models.Entry{{AccountID: funding, Amount: -100}, {AccountID: id, Amount: 100}}})
	}

	listed, err := l.AccountsCreditedBefore(ctx, models.AccountUserCredits, time.Now().Add(time.Second), first-1, 1000)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, a := range listed {
		ids = append(ids, a.ID)
	}
	if len(ids) < 2 || ids[0] != first || ids[1] != second || slices.Contains(ids, empty) {
		t.Fatalf("listed %v, want %d and %d first and not %d", ids, first, second, empty)
	}
	page, err := l.AccountsCreditedBefore(ctx, models.AccountUserCredits, time.Now().Add(time.Second), first-1, 1)
	if err != nil || len(page) != 1 || page[0].ID != first {
		t.Fatalf("one-account page %v, err %v", page, err)
	}
	none, err := l.AccountsCreditedBefore(ctx, models.AccountUserCredits, time.Now().Add(-time.Hour), first-1, 1000)
	if err != nil || slices.ContainsFunc(none, func(a models.Account) bool { return a.ID == first }) {
		t.Fatalf("credited an hour ago: %v, err %v", none, err)
	}
}
