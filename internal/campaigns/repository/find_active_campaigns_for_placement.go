package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

// The placement filter is a subquery so every campaign still lists all of its
// placements.
const findActiveCampaignsForPlacementSQL = campaignSelect + `
	WHERE c.status = 'active'
	  AND c.starts_at <= $2
	  AND (c.ends_at IS NULL OR c.ends_at > $2)
	  AND c.id IN (SELECT campaign_id FROM campaign_placements WHERE placement_id = $1)
	GROUP BY c.id
	ORDER BY c.id`

// Active campaigns inside their schedule at now that list the placement.
// Money that lives in the ledger is left at zero.
func FindActiveCampaignsForPlacement(ctx context.Context, q Querier, placementID string, now time.Time) ([]models.Campaign, error) {
	rows, err := q.Query(ctx, findActiveCampaignsForPlacementSQL, placementID, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var campaigns []models.Campaign
	for rows.Next() {
		c, err := scanCampaign(rows)
		if err != nil {
			return nil, err
		}
		campaigns = append(campaigns, c)
	}
	return campaigns, rows.Err()
}
