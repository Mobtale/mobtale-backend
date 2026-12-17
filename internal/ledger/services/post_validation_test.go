package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

func TestPostRejectsInvalidRequests(t *testing.T) {
	l, _ := newTestLedger(t)
	cash := mustAccount(t, l, models.AccountBrandCash, "b", true)
	budget := mustAccount(t, l, models.AccountCampaignBudget, "c", false)

	cases := []struct {
		req  models.PostRequest
		want error
	}{
		{models.PostRequest{Kind: "x", Entries: []models.Entry{{AccountID: cash, Amount: -1}, {AccountID: budget, Amount: 1}}}, models.ErrMissingIdempotencyKey},
		{models.PostRequest{Kind: "x", IdempotencyKey: "k1"}, models.ErrNoEntries},
		{models.PostRequest{Kind: "x", IdempotencyKey: "k2", Entries: []models.Entry{{AccountID: cash, Amount: -2}, {AccountID: budget, Amount: 1}}}, models.ErrUnbalanced},
		{models.PostRequest{Kind: "x", IdempotencyKey: "k3", Entries: []models.Entry{{AccountID: cash, Amount: -1}, {AccountID: 999999, Amount: 1}}}, models.ErrAccountNotFound},
	}
	for _, c := range cases {
		if _, err := l.Post(context.Background(), c.req); !errors.Is(err, c.want) {
			t.Errorf("%q: got %v, want %v", c.req.IdempotencyKey, err, c.want)
		}
	}
}

func TestInsufficientFundsWritesNothingAndFreesKey(t *testing.T) {
	l, pool := newTestLedger(t)
	user := mustAccount(t, l, models.AccountUserCredits, "u", false)
	redeemed := mustAccount(t, l, models.AccountRedeemedCredits, "p", false)
	cash := mustAccount(t, l, models.AccountBrandCash, "b", true)
	redeem := models.PostRequest{Kind: "redeem", IdempotencyKey: "r1", Entries: []models.Entry{{AccountID: user, Amount: -100}, {AccountID: redeemed, Amount: 100}}}

	if _, err := l.Post(context.Background(), redeem); !errors.Is(err, models.ErrInsufficientFunds) {
		t.Fatalf("got %v, want ErrInsufficientFunds", err)
	}
	var count int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM ledger_transactions`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("transactions written: %d (%v)", count, err)
	}

	mustPost(t, l, models.PostRequest{Kind: "topup", IdempotencyKey: "t1", Entries: []models.Entry{{AccountID: cash, Amount: -100}, {AccountID: user, Amount: 100}}})
	mustPost(t, l, redeem)
}
