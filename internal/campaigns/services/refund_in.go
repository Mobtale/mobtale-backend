package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerposting "github.com/Mobtale/mobtale-backend/internal/ledger/posting"
)

// refundIn moves what is left in the campaign's budget back to the brand and
// marks the campaign refunded, inside the caller's transaction. The campaign
// row must already be locked for update. The ledger key is one per campaign,
// so a refund can never be posted twice.
func (s *Campaigns) refundIn(ctx context.Context, tx pgx.Tx, campaign models.Campaign, brandCashID int64) error {
	left, err := s.ledger.BalanceInTx(ctx, tx, campaign.BudgetAccountID)
	if err != nil {
		return fmt.Errorf("read campaign budget: %w", err)
	}
	if left > 0 {
		funding, err := ledgerposting.FundCampaign(brandCashID, campaign.BudgetAccountID, left)
		if err != nil {
			return err
		}
		_, err = s.ledger.PostInTx(ctx, tx, ledgermodels.PostRequest{
			Kind:           models.LedgerKindRefundCampaign,
			IdempotencyKey: rules.RefundIdempotencyKey(campaign.ID),
			Entries:        ledgerposting.Reverse(funding),
			Metadata:       map[string]any{"campaign_id": campaign.ID, "brand_id": campaign.BrandID},
		})
		if err != nil {
			return fmt.Errorf("refund campaign: %w", err)
		}
	}
	if err := repository.MarkCampaignRefunded(ctx, tx, campaign.ID); err != nil {
		return fmt.Errorf("mark campaign refunded: %w", err)
	}
	return nil
}
