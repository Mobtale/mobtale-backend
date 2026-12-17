package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerposting "github.com/Mobtale/mobtale-backend/internal/ledger/posting"
)

// Brand cash may go negative: it records what the brand owes Mobtale until
// payment collection exists.
func (s *Campaigns) FundCampaign(ctx context.Context, id string, amountPaise int64, idempotencyKey string) (models.Campaign, error) {
	if err := rules.ValidateFunding(amountPaise, idempotencyKey); err != nil {
		return models.Campaign{}, err
	}
	campaign, err := repository.FindCampaign(ctx, s.pool, id)
	if err != nil {
		return models.Campaign{}, err
	}
	if campaign.Status == models.StatusEnded {
		return models.Campaign{}, models.ErrStatusConflict
	}
	brandCash, err := s.ledger.EnsureAccount(ctx, ledgermodels.AccountBrandCash, campaign.BrandID, "", true)
	if err != nil {
		return models.Campaign{}, fmt.Errorf("brand cash account: %w", err)
	}
	entries, err := ledgerposting.FundCampaign(brandCash.ID, campaign.BudgetAccountID, amountPaise)
	if err != nil {
		return models.Campaign{}, err
	}
	_, err = s.ledger.Post(ctx, ledgermodels.PostRequest{
		Kind:           models.LedgerKindFundCampaign,
		IdempotencyKey: rules.FundIdempotencyKey(campaign.ID, idempotencyKey),
		Entries:        entries,
		Metadata:       map[string]any{"campaign_id": campaign.ID, "brand_id": campaign.BrandID},
	})
	if errors.Is(err, ledgermodels.ErrIdempotencyConflict) {
		return models.Campaign{}, models.ErrFundingKeyReused
	}
	if err != nil {
		return models.Campaign{}, fmt.Errorf("fund campaign: %w", err)
	}
	return s.GetCampaign(ctx, campaign.ID)
}
