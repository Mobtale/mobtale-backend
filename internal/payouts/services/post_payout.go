package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerposting "github.com/Mobtale/mobtale-backend/internal/ledger/posting"
	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
	"github.com/Mobtale/mobtale-backend/internal/payouts/rules"
)

// post moves a new payout into the publisher's settlement account; the
// ledger refuses to take more than an account holds (ErrExceedsPayable).
func (s *Payouts) post(ctx context.Context, tx pgx.Tx, p models.Payout, from owedAccounts, fromRedeemed, fromPayable int64) error {
	settlement, err := s.ledger.EnsureAccountInTx(ctx, tx, ledgermodels.AccountSettlement, p.PublisherID, false)
	if err != nil {
		return err
	}
	entries, err := ledgerposting.PayOutPublisher(from.redeemed.ID, from.payable.ID, settlement.ID, fromRedeemed, fromPayable)
	if err != nil {
		return err
	}
	_, err = s.ledger.PostInTx(ctx, tx, ledgermodels.PostRequest{
		Kind:           models.LedgerKindPayout,
		IdempotencyKey: rules.PayoutKey(p.PublisherID, p.PayoutRef),
		Entries:        entries,
		Metadata:       map[string]any{"payout_id": p.ID, "publisher_id": p.PublisherID, "payout_ref": p.PayoutRef},
	})
	if errors.Is(err, ledgermodels.ErrInsufficientFunds) {
		return models.ErrExceedsPayable
	}
	if err != nil {
		return fmt.Errorf("post payout: %w", err)
	}
	return nil
}
