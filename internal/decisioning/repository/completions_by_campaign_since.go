package repository

import (
	"context"
	"time"
)

const completionsByCampaignSinceSQL = `
	SELECT campaign_id, count(*) FROM deliveries
	WHERE partner_user_id = $1 AND completed_at >= $2
	GROUP BY campaign_id`

// CompletionsByCampaignSince counts the user's completions of each campaign
// from since on. Campaigns with none are left out.
func CompletionsByCampaignSince(ctx context.Context, q Querier, partnerUserID string, since time.Time) (map[string]int, error) {
	rows, err := q.Query(ctx, completionsByCampaignSinceSQL, partnerUserID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		counts[id] = n
	}
	return counts, rows.Err()
}
