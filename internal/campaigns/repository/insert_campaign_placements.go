package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

const insertCampaignPlacementsSQL = `
	INSERT INTO campaign_placements (campaign_id, placement_id)
	SELECT $1, unnest($2::text[])`

func InsertCampaignPlacements(ctx context.Context, q Querier, campaignID string, placementIDs []string) error {
	_, err := q.Exec(ctx, insertCampaignPlacementsSQL, campaignID, placementIDs)
	if isForeignKeyViolation(err) {
		return models.ErrPlacementNotFound
	}
	return err
}
