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

// SpendRedemption moves a confirmed redemption's credits from the user's
// wallet to the publisher's redeemed credits, inside the caller's
// transaction and once per redemption. The wallet never goes negative.
func (c *Credits) SpendRedemption(ctx context.Context, tx pgx.Tx, s models.RedemptionSpend) error {
	wallet, err := c.ledger.EnsureAccountInTx(ctx, tx, ledgermodels.AccountUserCredits, s.PartnerUserID, false)
	if err != nil {
		return err
	}
	redeemed, err := c.ledger.EnsureAccountInTx(ctx, tx, ledgermodels.AccountRedeemedCredits, s.PublisherID, false)
	if err != nil {
		return err
	}
	entries, err := ledgerposting.RedeemCredits(wallet.ID, redeemed.ID, s.AmountPaise)
	if err != nil {
		return err
	}
	_, err = c.ledger.PostInTx(ctx, tx, ledgermodels.PostRequest{
		Kind:           models.LedgerKindRedeem,
		IdempotencyKey: rules.RedemptionKey(s.RedemptionID),
		Entries:        entries,
		Metadata: map[string]any{
			models.MetadataRedemptionID: s.RedemptionID,
			models.MetadataOrderRef:     s.OrderRef,
		},
	})
	if errors.Is(err, ledgermodels.ErrInsufficientFunds) {
		return models.ErrInsufficientCredits
	}
	if err != nil {
		return fmt.Errorf("spend redemption: %w", err)
	}
	return nil
}
