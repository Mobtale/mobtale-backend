package services

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
)

// ServableCampaignsForPlacement returns the campaigns that may be shown on the
// placement at now, with their budget and today's spend filled in: active,
// inside their schedule, and with budget and daily budget left for one
// engagement.
func (s *Campaigns) ServableCampaignsForPlacement(ctx context.Context, placementID string, now time.Time) ([]models.Campaign, error) {
	active, err := repository.FindActiveCampaignsForPlacement(ctx, s.pool, placementID, now)
	if err != nil {
		return nil, err
	}
	servable := make([]models.Campaign, 0, len(active))
	for i := range active {
		if err := s.fillMoney(ctx, &active[i], now); err != nil {
			return nil, err
		}
		if active[i].ServingNow {
			servable = append(servable, active[i])
		}
	}
	return servable, nil
}
