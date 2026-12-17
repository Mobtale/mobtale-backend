package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// Ending a campaign refunds what is left of its budget to the brand in the
// same transaction: the campaign is ended and refunded, or neither.
func (s *Campaigns) ChangeCampaignStatus(ctx context.Context, id, action string) (models.Campaign, error) {
	var brandCashID int64
	if action == models.ActionEnd {
		// Made before the transaction, so the transaction needs no second
		// database connection.
		campaign, err := repository.FindCampaign(ctx, s.pool, id)
		if err != nil {
			return models.Campaign{}, err
		}
		brandCash, err := s.ledger.EnsureAccount(ctx, ledgermodels.AccountBrandCash, campaign.BrandID, "", true)
		if err != nil {
			return models.Campaign{}, fmt.Errorf("brand cash account: %w", err)
		}
		brandCashID = brandCash.ID
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		campaign, err := repository.LockCampaignForStatusChange(ctx, tx, id)
		if err != nil {
			return err
		}
		next, err := rules.NextStatus(campaign.Status, action)
		if err != nil {
			return err
		}
		if rules.NeedsBudgetToServe(action) {
			budget, err := s.ledger.BalanceInTx(ctx, tx, campaign.BudgetAccountID)
			if err != nil {
				return fmt.Errorf("read campaign budget: %w", err)
			}
			if budget < campaign.PricePaise {
				return models.ErrBudgetTooLow
			}
		}
		if err := repository.UpdateCampaignStatus(ctx, tx, id, next); err != nil {
			return err
		}
		if next == models.StatusEnded {
			return s.refundIn(ctx, tx, campaign, brandCashID)
		}
		return nil
	})
	if err != nil {
		return models.Campaign{}, err
	}
	return s.GetCampaign(ctx, id)
}
