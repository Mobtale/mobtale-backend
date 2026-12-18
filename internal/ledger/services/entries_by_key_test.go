package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

func TestEntriesByKeyReturnsWhatWasPostedInOrder(t *testing.T) {
	l, pool := newTestLedger(t)
	ctx := context.Background()
	cash := mustAccount(t, l, models.AccountBrandCash, "brd_ek", true)
	budget := mustAccount(t, l, models.AccountCampaignBudget, "cmp_ek", false)
	posted := []models.Entry{{AccountID: cash, Amount: -700}, {AccountID: budget, Amount: 700}}
	mustPost(t, l, models.PostRequest{Kind: "fund", IdempotencyKey: "ek:1", Entries: posted})

	var got []models.Entry
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var err error
		got, err = l.EntriesByKeyInTx(ctx, tx, "ek:1")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != posted[0] || got[1] != posted[1] {
		t.Fatalf("entries = %+v; want %+v", got, posted)
	}
}

func TestEntriesByKeyForAnUnknownKeyIsNotFound(t *testing.T) {
	l, pool := newTestLedger(t)
	ctx := context.Background()
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		_, err := l.EntriesByKeyInTx(ctx, tx, "ek:missing")
		return err
	})
	if !errors.Is(err, models.ErrTransactionNotFound) {
		t.Fatalf("err = %v; want ErrTransactionNotFound", err)
	}
}
