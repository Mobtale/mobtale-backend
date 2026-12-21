package repository

import (
	"context"
	"time"
)

const deleteExpiredSessionsSQL = `DELETE FROM dashboard_sessions WHERE user_id = $1 AND expires_at <= $2`

// DeleteExpiredSessions clears one user's sessions that no longer work, so they don't pile up.
func DeleteExpiredSessions(ctx context.Context, q Querier, userID string, now time.Time) error {
	_, err := q.Exec(ctx, deleteExpiredSessionsSQL, userID, now)
	return err
}
