package repository

import "context"

const findUnrefundedEndedCampaignIDsSQL = `
	SELECT id FROM campaigns
	WHERE status = 'ended' AND refunded_at IS NULL
	ORDER BY ended_at
	LIMIT $1`

// Ended campaigns still holding budget back for gigs that were in progress
// when they ended.
func FindUnrefundedEndedCampaignIDs(ctx context.Context, q Querier, limit int) ([]string, error) {
	return collectIDs(ctx, q, findUnrefundedEndedCampaignIDsSQL, limit)
}
