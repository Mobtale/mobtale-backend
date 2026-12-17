package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/posting"
)

func TestSameKeySameEntriesReplays(t *testing.T) {
	l, _ := newTestLedger(t)
	cash := mustAccount(t, l, models.AccountBrandCash, "b", true)
	budget := mustAccount(t, l, models.AccountCampaignBudget, "c", false)
	entries, _ := posting.FundCampaign(cash, budget, 1000)

	first := mustPost(t, l, models.PostRequest{Kind: "fund", IdempotencyKey: "fund:c:1", Entries: entries})
	second := mustPost(t, l, models.PostRequest{Kind: "fund", IdempotencyKey: "fund:c:1", Entries: entries})

	if first.Replayed || !second.Replayed || first.TransactionID != second.TransactionID {
		t.Fatalf("first=%+v second=%+v", first, second)
	}
	if got := mustBalance(t, l, budget); got != 1000 {
		t.Fatalf("budget %d, want 1000", got)
	}
}

func TestSameKeyDifferentEntriesConflicts(t *testing.T) {
	l, _ := newTestLedger(t)
	cash := mustAccount(t, l, models.AccountBrandCash, "b", true)
	budget := mustAccount(t, l, models.AccountCampaignBudget, "c", false)
	thousand, _ := posting.FundCampaign(cash, budget, 1000)
	twoThousand, _ := posting.FundCampaign(cash, budget, 2000)

	mustPost(t, l, models.PostRequest{Kind: "fund", IdempotencyKey: "fund:c:1", Entries: thousand})
	_, err := l.Post(context.Background(), models.PostRequest{Kind: "fund", IdempotencyKey: "fund:c:1", Entries: twoThousand})
	if !errors.Is(err, models.ErrIdempotencyConflict) {
		t.Fatalf("got %v, want ErrIdempotencyConflict", err)
	}
	if got := mustBalance(t, l, budget); got != 1000 {
		t.Fatalf("budget %d, want 1000", got)
	}
}
