package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	"github.com/Mobtale/mobtale-backend/internal/credits/rules"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerposting "github.com/Mobtale/mobtale-backend/internal/ledger/posting"
)

// ReverseEngagement posts the exact opposite of an engagement's payment
// inside the caller's transaction, once however often it is retried, and
// returns the credits it took from the user. It holds the wallet's redemption
// lock so no reservation can spend credits it is taking back, and refuses
// when the user has already spent or reserved them.
func (r *Reversals) ReverseEngagement(ctx context.Context, tx pgx.Tx, rev models.EngagementReversal) (int64, error) {
	if err := r.locks.LockWallet(ctx, tx, rev.PartnerUserID); err != nil {
		return 0, fmt.Errorf("lock wallet: %w", err)
	}
	original := rules.EngagementKey(rev.EngagementID)
	entries, err := r.ledger.EntriesByKeyInTx(ctx, tx, original)
	if errors.Is(err, ledgermodels.ErrTransactionNotFound) {
		return 0, models.ErrEngagementNotPaid
	}
	if err != nil {
		return 0, err
	}
	if done, err := r.ledger.EntriesByKeyInTx(ctx, tx, rules.ReversalKey(original)); err == nil {
		return r.reversedCredits(ctx, tx, rev.PartnerUserID, done)
	} else if !errors.Is(err, ledgermodels.ErrTransactionNotFound) {
		return 0, err
	}
	wallet, err := r.ledger.EnsureAccountInTx(ctx, tx, ledgermodels.AccountUserCredits, rev.PartnerUserID, false)
	if err != nil {
		return 0, err
	}
	rewardPaise := rules.PaidTo(entries, wallet.ID)
	balance, err := r.ledger.BalanceInTx(ctx, tx, wallet.ID)
	if err != nil {
		return 0, err
	}
	reserved, err := r.reservations.ReservedPaise(ctx, rev.PartnerUserID)
	if err != nil {
		return 0, fmt.Errorf("reserved credits: %w", err)
	}
	if !rules.HasAvailable(balance, reserved, rewardPaise) {
		return 0, models.ErrInsufficientCredits
	}
	_, err = r.ledger.PostInTx(ctx, tx, ledgermodels.PostRequest{
		Kind:           models.LedgerKindReversal,
		IdempotencyKey: rules.ReversalKey(original),
		Entries:        ledgerposting.Reverse(entries),
		Metadata: map[string]any{
			models.MetadataEngagementID:   rev.EngagementID,
			models.MetadataReversalReason: rev.Reason,
		},
	})
	if errors.Is(err, ledgermodels.ErrInsufficientFunds) {
		return 0, models.ErrReversalNotCovered
	}
	if err != nil {
		return 0, fmt.Errorf("post reversal: %w", err)
	}
	return rules.CreditsOf(rewardPaise, r.settings.CreditValuePaise), nil
}
