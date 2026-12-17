package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

func TestPostInTxMovesMoneyOnlyIfTheCallerCommits(t *testing.T) {
	l, pool := newTestLedger(t)
	ctx := context.Background()
	cash := mustAccount(t, l, models.AccountBrandCash, "brd_tx", true)
	budget := mustAccount(t, l, models.AccountCampaignBudget, "cmp_tx", false)
	entries := []models.Entry{{AccountID: cash, Amount: -500}, {AccountID: budget, Amount: 500}}
	errCallerFailed := errors.New("caller failed after posting")

	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := l.PostInTx(ctx, tx, models.PostRequest{Kind: "fund", IdempotencyKey: "tx:1", Entries: entries}); err != nil {
			return err
		}
		return errCallerFailed
	})
	if !errors.Is(err, errCallerFailed) || mustBalance(t, l, budget) != 0 {
		t.Fatalf("rolled back: err %v, budget %d; want the caller's error and nothing moved", err, mustBalance(t, l, budget))
	}

	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := l.PostInTx(ctx, tx, models.PostRequest{Kind: "fund", IdempotencyKey: "tx:1", Entries: entries}); err != nil {
			return err
		}
		balance, err := l.BalanceInTx(ctx, tx, budget)
		if err != nil || balance != 500 {
			t.Errorf("balance inside the transaction = %d, err %v; want 500", balance, err)
		}
		return nil
	})
	if err != nil || mustBalance(t, l, budget) != 500 {
		t.Fatalf("committed: err %v, budget %d; want 500 (the key was free again after the rollback)", err, mustBalance(t, l, budget))
	}
}
