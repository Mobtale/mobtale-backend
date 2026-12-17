package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerposting "github.com/Mobtale/mobtale-backend/internal/ledger/posting"
)

// Brand cash may go negative: it records what the brand owes Mobtale until
// payment collection exists. The ledger posts inside the same transaction
// that share-locks the campaign row, so an end (which refunds) waits for
// funds already under way and no fund lands after the refund.
func (s *Campaigns) FundCampaign(ctx context.Context, id string, amountPaise int64, idempotencyKey string) (models.Campaign, error) {
	if err := rules.ValidateFunding(amountPaise, idempotencyKey); err != nil {
		return models.Campaign{}, err
	}
	campaign, err := repository.FindCampaign(ctx, s.pool, id)
	if err != nil {
		return models.Campaign{}, err
	}
	brandCash, err := s.ledger.EnsureAccount(ctx, ledgermodels.AccountBrandCash, campaign.BrandID, "", true)
	if err != nil {
		return models.Campaign{}, fmt.Errorf("brand cash account: %w", err)
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		status, budgetAccountID, err := repository.LockCampaignForFunding(ctx, tx, id)
		if err != nil {
			return err
		}
		if status == models.StatusEnded {
			return models.ErrStatusConflict
		}
		entries, err := ledgerposting.FundCampaign(brandCash.ID, budgetAccountID, amountPaise)
		if err != nil {
			return err
		}
		_, err = s.ledger.PostInTx(ctx, tx, ledgermodels.PostRequest{
			Kind:           models.LedgerKindFundCampaign,
			IdempotencyKey: rules.FundIdempotencyKey(id, idempotencyKey),
			Entries:        entries,
			Metadata:       map[string]any{"campaign_id": id, "brand_id": campaign.BrandID},
		})
		if errors.Is(err, ledgermodels.ErrIdempotencyConflict) {
			return models.ErrFundingKeyReused
		}
		if err != nil {
			return fmt.Errorf("fund campaign: %w", err)
		}
		return nil
	})
	if err != nil {
		return models.Campaign{}, err
	}
	return s.GetCampaign(ctx, id)
}
