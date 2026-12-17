package services

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
)

func (s *Campaigns) GetCampaign(ctx context.Context, id string) (models.Campaign, error) {
	campaign, err := repository.FindCampaign(ctx, s.pool, id)
	if err != nil {
		return models.Campaign{}, err
	}
	if err := s.fillMoney(ctx, &campaign, time.Now()); err != nil {
		return models.Campaign{}, err
	}
	return campaign, nil
}
