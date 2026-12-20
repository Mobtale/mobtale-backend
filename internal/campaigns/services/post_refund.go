package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerposting "github.com/Mobtale/mobtale-backend/internal/ledger/posting"
)

// postRefund moves paise from the campaign's budget back to the brand's cash
// account under key. Nothing is posted for zero.
func (s *Campaigns) postRefund(ctx context.Context, tx pgx.Tx, campaign models.Campaign, brandCashID, paise int64, key string) error {
	if paise <= 0 {
		return nil
	}
	funding, err := ledgerposting.FundCampaign(brandCashID, campaign.BudgetAccountID, paise)
	if err != nil {
		return err
	}
	_, err = s.ledger.PostInTx(ctx, tx, ledgermodels.PostRequest{
		Kind:           models.LedgerKindRefundCampaign,
		IdempotencyKey: key,
		Entries:        ledgerposting.Reverse(funding),
		Metadata:       map[string]any{"campaign_id": campaign.ID, "brand_id": campaign.BrandID},
	})
	if err != nil {
		return fmt.Errorf("refund campaign: %w", err)
	}
	return nil
}
