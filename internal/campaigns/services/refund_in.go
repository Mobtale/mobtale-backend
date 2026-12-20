package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

// refundIn moves what is left in the campaign's budget back to the brand,
// inside the caller's transaction, keeping back what is still held for gigs
// in progress so those users are paid when they complete. With nothing held
// the campaign is marked refunded; otherwise the worker refunds the rest once
// the gigs finish or expire. The campaign row must already be locked for
// update. The ledger key is one per campaign, so this refund can never be
// posted twice.
func (s *Campaigns) refundIn(ctx context.Context, tx pgx.Tx, campaign models.Campaign, brandCashID int64) error {
	held, err := s.held.HeldPaiseInTx(ctx, tx, campaign.ID)
	if err != nil {
		return fmt.Errorf("read held budget: %w", err)
	}
	left, err := s.ledger.BalanceInTx(ctx, tx, campaign.BudgetAccountID)
	if err != nil {
		return fmt.Errorf("read campaign budget: %w", err)
	}
	refund := rules.RefundablePaise(left, held)
	if err := s.postRefund(ctx, tx, campaign, brandCashID, refund, rules.RefundIdempotencyKey(campaign.ID)); err != nil {
		return err
	}
	if held > 0 {
		return nil
	}
	if err := repository.MarkCampaignRefunded(ctx, tx, campaign.ID); err != nil {
		return fmt.Errorf("mark campaign refunded: %w", err)
	}
	return nil
}
