package services_test

import (
	"context"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/posting"
)

func TestLedgerRowsCannotBeUpdatedOrDeleted(t *testing.T) {
	l, pool := newTestLedger(t)
	cash := mustAccount(t, l, models.AccountBrandCash, "b", true)
	budget := mustAccount(t, l, models.AccountCampaignBudget, "c", false)
	entries, _ := posting.FundCampaign(cash, budget, 1000)
	mustPost(t, l, models.PostRequest{Kind: "fund", IdempotencyKey: "f1", Entries: entries})

	if _, err := pool.Exec(context.Background(), `UPDATE ledger_entries SET amount = 1`); err == nil {
		t.Fatal("update must be rejected")
	}
	if _, err := pool.Exec(context.Background(), `DELETE FROM ledger_transactions`); err == nil {
		t.Fatal("delete must be rejected")
	}
}

func TestReversalRestoresBalances(t *testing.T) {
	l, _ := newTestLedger(t)
	cash := mustAccount(t, l, models.AccountBrandCash, "b", true)
	budget := mustAccount(t, l, models.AccountCampaignBudget, "c", false)
	entries, _ := posting.FundCampaign(cash, budget, 1000)
	mustPost(t, l, models.PostRequest{Kind: "fund", IdempotencyKey: "f1", Entries: entries})
	mustPost(t, l, models.PostRequest{Kind: "fund_reversed", IdempotencyKey: "reverse:f1", Entries: posting.Reverse(entries)})

	if b, c := mustBalance(t, l, budget), mustBalance(t, l, cash); b != 0 || c != 0 {
		t.Fatalf("budget=%d cash=%d, want 0/0", b, c)
	}
}
