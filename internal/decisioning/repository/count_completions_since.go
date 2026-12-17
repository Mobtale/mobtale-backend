package repository

import (
	"context"
	"time"
)

const countCompletionsSinceSQL = `
	SELECT count(*) FROM deliveries WHERE partner_user_id = $1 AND completed_at >= $2`

// CountCompletionsSince counts the gigs the user completed from since on.
// A partner user belongs to one partner, so this is per partner.
func CountCompletionsSince(ctx context.Context, q Querier, partnerUserID string, since time.Time) (int, error) {
	var n int
	err := q.QueryRow(ctx, countCompletionsSinceSQL, partnerUserID, since).Scan(&n)
	return n, err
}
