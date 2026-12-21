package repository

import (
	"context"
	"time"
)

// Never moves a user's seen time back.
const markSeenSQL = `
	INSERT INTO notifications_seen (user_id, seen_through) VALUES ($1, $2)
	ON CONFLICT (user_id) DO UPDATE SET seen_through = greatest(notifications_seen.seen_through, excluded.seen_through)`

func MarkSeen(ctx context.Context, q Querier, userID string, through time.Time) error {
	_, err := q.Exec(ctx, markSeenSQL, userID, through)
	return err
}
