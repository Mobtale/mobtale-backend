package repository

import (
	"context"
	"time"
)

const deleteExpiredSessionsSQL = `
	WITH doomed AS (
		SELECT id FROM sdk_sessions
		WHERE expires_at < now() - $1::bigint * interval '1 microsecond'
		ORDER BY expires_at
		LIMIT $2
	)
	DELETE FROM sdk_sessions s USING doomed WHERE s.id = doomed.id`

// DeleteExpiredSessions removes up to batch sessions that expired more than
// keepFor ago, and reports how many it removed.
func DeleteExpiredSessions(ctx context.Context, q Querier, keepFor time.Duration, batch int) (int, error) {
	tag, err := q.Exec(ctx, deleteExpiredSessionsSQL, keepFor.Microseconds(), batch)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}
