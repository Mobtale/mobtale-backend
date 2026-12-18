package repository

import (
	"context"
	"time"
)

const markEngagementReversedSQL = `
	UPDATE engagements
	SET reversed_at = $2, reversal_reason = $3
	WHERE id = $1 AND status = 'verified' AND reversed_at IS NULL`

func MarkEngagementReversed(ctx context.Context, q Querier, id string, at time.Time, reason string) error {
	_, err := q.Exec(ctx, markEngagementReversedSQL, id, at, reason)
	return err
}
