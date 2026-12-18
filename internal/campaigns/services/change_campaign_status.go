package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// Ending a campaign refunds what is left of its budget to the brand in the
// same transaction: the campaign is ended and refunded, or neither. Pausing
// or ending a serving campaign also tells each publisher showing it, in the
// same transaction, when a stop notifier is set.
func (s *Campaigns) ChangeCampaignStatus(ctx context.Context, id, action string) (models.Campaign, error) {
	var brandCashID int64
	var placementsByPublisher map[string][]string
	notify := s.notifier != nil && (action == models.ActionPause || action == models.ActionEnd)
	if action == models.ActionEnd || notify {
		// Read before the transaction, so the transaction needs no second
		// database connection.
		campaign, err := repository.FindCampaign(ctx, s.pool, id)
		if err != nil {
			return models.Campaign{}, err
		}
		if action == models.ActionEnd {
			brandCash, err := s.ledger.EnsureAccount(ctx, ledgermodels.AccountBrandCash, campaign.BrandID, "", true)
			if err != nil {
				return models.Campaign{}, fmt.Errorf("brand cash account: %w", err)
			}
			brandCashID = brandCash.ID
		}
		if notify {
			// A campaign's placements never change, so this holds inside
			// the transaction too.
			publisherOf, err := s.placements.PlacementPublishers(ctx, campaign.PlacementIDs)
			if err != nil {
				return models.Campaign{}, fmt.Errorf("placement publishers: %w", err)
			}
			placementsByPublisher = rules.PlacementsByPublisher(campaign.PlacementIDs, publisherOf)
		}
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
		if notify && rules.StopsServing(campaign.Status, next) {
			stopped := models.StoppedCampaign{
				CampaignID: id, BrandID: campaign.BrandID, Status: next,
				PlacementsByPublisher: placementsByPublisher, At: time.Now(),
			}
			if err := s.notifier.CampaignStopped(ctx, tx, stopped); err != nil {
				return fmt.Errorf("notify campaign stopped: %w", err)
			}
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
