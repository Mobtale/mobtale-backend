package repository

import "context"

const findExpiredCampaignIDsSQL = `
	SELECT id FROM campaigns
	WHERE status <> 'ended' AND ends_at IS NOT NULL AND ends_at <= now()
	ORDER BY ends_at
	LIMIT $1`

// Campaigns past their end time that have not been ended yet.
func FindExpiredCampaignIDs(ctx context.Context, q Querier, limit int) ([]string, error) {
	return collectIDs(ctx, q, findExpiredCampaignIDsSQL, limit)
}
