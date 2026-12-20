package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// refundHeldBack refunds what an ended campaign kept back for gigs in
// progress and marks it refunded, once nothing is held any more. It reports
// whether it did; a campaign still holding budget is left for later.
func (s *Campaigns) refundHeldBack(ctx context.Context, id string) (bool, error) {
	campaign, err := repository.FindCampaign(ctx, s.pool, id)
	if err != nil {
		return false, err
	}
	// Ensured before the transaction, so the transaction needs no second
	// database connection.
	brandCash, err := s.ledger.EnsureAccount(ctx, ledgermodels.AccountBrandCash, campaign.BrandID, "", true)
	if err != nil {
		return false, fmt.Errorf("brand cash account: %w", err)
	}
	refunded := false
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		campaign, found, err := repository.LockUnrefundedEndedCampaign(ctx, tx, id)
		if err != nil || !found {
			return err
		}
		held, err := s.held.HeldPaiseInTx(ctx, tx, id)
		if err != nil {
			return fmt.Errorf("read held budget: %w", err)
		}
		if held > 0 {
			return nil
		}
		left, err := s.ledger.BalanceInTx(ctx, tx, campaign.BudgetAccountID)
		if err != nil {
			return fmt.Errorf("read campaign budget: %w", err)
		}
		if err := s.postRefund(ctx, tx, campaign, brandCash.ID, left, rules.FinalRefundIdempotencyKey(id)); err != nil {
			return err
		}
		if err := repository.MarkCampaignRefunded(ctx, tx, id); err != nil {
			return fmt.Errorf("mark campaign refunded: %w", err)
		}
		refunded = true
		return nil
	})
	return refunded, err
}
