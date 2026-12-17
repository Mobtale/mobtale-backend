package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

// Empty brand or status matches all. A nil after starts at the newest.
const listCampaignsSQL = campaignSelect + `
	WHERE ($1::text = '' OR c.brand_id = $1)
	  AND ($2::text = '' OR c.status = $2)
	  AND ($3::timestamptz IS NULL OR (c.created_at, c.id) < ($3::timestamptz, $4::text))
	GROUP BY c.id
	ORDER BY c.created_at DESC, c.id DESC
	LIMIT $5`

// Newest first. Money that lives in the ledger is left at zero.
func ListCampaigns(ctx context.Context, q Querier, brandID, status string, after *models.PageCursor, limit int) ([]models.Campaign, error) {
	var afterAt *time.Time
	var afterID string
	if after != nil {
		afterAt, afterID = &after.CreatedAt, after.ID
	}
	rows, err := q.Query(ctx, listCampaignsSQL, brandID, status, afterAt, afterID, limit)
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
