package repository

import (
	"context"
	"time"
)

const deleteOldDecisionsSQL = `
	WITH doomed AS (
		SELECT d.id FROM ad_decisions d
		WHERE d.created_at < now() - $1::bigint * interval '1 microsecond'
		  AND NOT EXISTS (SELECT 1 FROM deliveries v WHERE v.decision_id = d.id)
		ORDER BY d.created_at
		LIMIT $2
	)
	DELETE FROM ad_decisions a USING doomed WHERE a.id = doomed.id`

// DeleteOldDecisions removes up to batch decisions made more than keepFor
// ago, with what they offered. A decision that created a delivery is kept:
// the delivery is a money record and points back to it.
func DeleteOldDecisions(ctx context.Context, q Querier, keepFor time.Duration, batch int) (int, error) {
	tag, err := q.Exec(ctx, deleteOldDecisionsSQL, keepFor.Microseconds(), batch)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}
