package services_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/posting"
)

func TestConcurrentDebitsNeverOverdraw(t *testing.T) {
	l, _ := newTestLedger(t)
	cash := mustAccount(t, l, models.AccountBrandCash, "b", true)
	user := mustAccount(t, l, models.AccountUserCredits, "u", false)
	redeemed := mustAccount(t, l, models.AccountRedeemedCredits, "p", false)
	mustPost(t, l, models.PostRequest{Kind: "topup", IdempotencyKey: "topup", Entries: []models.Entry{{AccountID: cash, Amount: -100}, {AccountID: user, Amount: 100}}})

	var succeeded, refused atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			entries, _ := posting.RedeemCredits(user, redeemed, 10)
			_, err := l.Post(context.Background(), models.PostRequest{Kind: "redeem", IdempotencyKey: fmt.Sprintf("r:%d", i), Entries: entries})
			switch {
			case err == nil:
				succeeded.Add(1)
			case errors.Is(err, models.ErrInsufficientFunds):
				refused.Add(1)
			default:
				t.Errorf("unexpected error: %v", err)
			}
		}(i)
	}
	wg.Wait()

	if succeeded.Load() != 10 || refused.Load() != 40 {
		t.Fatalf("succeeded=%d refused=%d, want 10/40", succeeded.Load(), refused.Load())
	}
	if got := mustBalance(t, l, user); got != 0 {
		t.Fatalf("balance %d, want 0", got)
	}
}

func TestConcurrentSameKeyMovesMoneyOnce(t *testing.T) {
	l, _ := newTestLedger(t)
	cash := mustAccount(t, l, models.AccountBrandCash, "b", true)
	budget := mustAccount(t, l, models.AccountCampaignBudget, "c", false)
	entries, _ := posting.FundCampaign(cash, budget, 500)

	var created, replayed atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := l.Post(context.Background(), models.PostRequest{Kind: "fund", IdempotencyKey: "same-key", Entries: entries})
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
	if got := mustBalance(t, l, budget); got != 500 {
		t.Fatalf("budget %d, want 500", got)
	}
}
