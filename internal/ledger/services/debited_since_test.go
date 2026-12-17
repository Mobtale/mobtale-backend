package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

func TestDebitedSinceCountsOnlyDebitsOfOtherKinds(t *testing.T) {
	l, _ := newTestLedger(t)
	ctx := context.Background()
	cash := mustAccount(t, l, models.AccountBrandCash, "brd_debits", true)
	budget := mustAccount(t, l, models.AccountCampaignBudget, "cmp_debits", false)
	revenue := mustAccount(t, l, models.AccountMobtaleRevenue, "mobtale", false)
	before := time.Now().Add(-time.Second)

	mustPost(t, l, models.PostRequest{Kind: "fund", IdempotencyKey: "debits:1", Entries: []models.Entry{{AccountID: cash, Amount: -5000}, {AccountID: budget, Amount: 5000}}})
	mustPost(t, l, models.PostRequest{Kind: "spend", IdempotencyKey: "debits:2", Entries: []models.Entry{{AccountID: budget, Amount: -1000}, {AccountID: revenue, Amount: 1000}}})
	mustPost(t, l, models.PostRequest{Kind: "spend", IdempotencyKey: "debits:3", Entries: []models.Entry{{AccountID: budget, Amount: -700}, {AccountID: revenue, Amount: 700}}})
	mustPost(t, l, models.PostRequest{Kind: "refund", IdempotencyKey: "debits:4", Entries: []models.Entry{{AccountID: budget, Amount: -300}, {AccountID: cash, Amount: 300}}})

	got, err := l.DebitedSince(ctx, budget, before, "refund")
	if err != nil || got != 1700 {
		t.Fatalf("debited = %d, err %v, want 1700", got, err)
	}
	got, err = l.DebitedSince(ctx, budget, time.Now().Add(time.Hour))
	if err != nil || got != 0 {
		t.Fatalf("debited after now = %d, err %v, want 0", got, err)
	}
}
