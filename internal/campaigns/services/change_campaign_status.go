package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func (s *Campaigns) ChangeCampaignStatus(ctx context.Context, id, action string) (models.Campaign, error) {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		current, pricePaise, budgetAccountID, err := repository.LockCampaignForStatusChange(ctx, tx, id)
		if err != nil {
			return err
		}
		next, err := rules.NextStatus(current, action)
		if err != nil {
			return err
		}
		if rules.NeedsBudgetToServe(action) {
			budget, err := s.ledger.Balance(ctx, budgetAccountID)
			if err != nil {
				return fmt.Errorf("read campaign budget: %w", err)
			}
			if budget < pricePaise {
				return models.ErrBudgetTooLow
			}
		}
		return repository.UpdateCampaignStatus(ctx, tx, id, next)
	})
	if err != nil {
		return models.Campaign{}, err
	}
	return s.GetCampaign(ctx, id)
}
