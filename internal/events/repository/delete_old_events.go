package repository

import (
	"context"
	"time"
)

const deleteOldEventsSQL = `
	WITH doomed AS (
		SELECT id FROM sdk_events
		WHERE received_at < now() - $1::bigint * interval '1 microsecond'
		ORDER BY received_at
		LIMIT $2
	)
	DELETE FROM sdk_events e USING doomed WHERE e.id = doomed.id`

// DeleteOldEvents removes up to batch events received more than keepFor ago.
func DeleteOldEvents(ctx context.Context, q Querier, keepFor time.Duration, batch int) (int, error) {
	tag, err := q.Exec(ctx, deleteOldEventsSQL, keepFor.Microseconds(), batch)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}
