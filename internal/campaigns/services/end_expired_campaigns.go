package services

import (
	"context"
	"errors"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
)

// EndExpiredCampaigns ends, and so refunds, up to batch campaigns whose end
// time has passed. It returns how many it ended.
func (s *Campaigns) EndExpiredCampaigns(ctx context.Context, batch int) (int, error) {
	ids, err := repository.FindExpiredCampaignIDs(ctx, s.pool, batch)
	if err != nil {
		return 0, err
	}
	ended := 0
	for _, id := range ids {
		_, err := s.ChangeCampaignStatus(ctx, id, models.ActionEnd)
		switch {
		case err == nil:
			ended++
		case errors.Is(err, models.ErrStatusConflict):
			// Someone else ended it in the meantime.
		default:
			return ended, err
		}
	}
	return ended, nil
}
