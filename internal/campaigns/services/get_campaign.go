package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
)

func (s *Campaigns) GetCampaign(ctx context.Context, id string) (models.Campaign, error) {
	campaign, err := repository.FindCampaign(ctx, s.pool, id)
	if err != nil {
		return models.Campaign{}, err
	}
	campaign.BudgetPaise, err = s.ledger.Balance(ctx, campaign.BudgetAccountID)
	if err != nil {
		return models.Campaign{}, fmt.Errorf("read campaign budget: %w", err)
	}
	return campaign, nil
}
