package repository

import (
	"context"
	"time"
)

const heldPaiseByCampaignSQL = `
	SELECT campaign_id, sum(price_paise)::bigint FROM deliveries
	WHERE campaign_id = ANY($1::text[]) AND completed_at IS NULL AND environment = 'live'
	  AND (expires_at > $2 OR held_until > $2)
	GROUP BY campaign_id`

// HeldPaiseByCampaign sums the prices of open live deliveries per campaign,
// including expired ones a started engagement still holds:
// money promised to users who may still complete. Sandbox deliveries hold
// nothing. Campaigns with no holds are left out.
func HeldPaiseByCampaign(ctx context.Context, q Querier, campaignIDs []string, now time.Time) (map[string]int64, error) {
	rows, err := q.Query(ctx, heldPaiseByCampaignSQL, campaignIDs, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	held := map[string]int64{}
	for rows.Next() {
		var id string
		var paise int64
		if err := rows.Scan(&id, &paise); err != nil {
			return nil, err
		}
		held[id] = paise
	}
	return held, rows.Err()
}
