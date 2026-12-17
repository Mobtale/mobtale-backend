package repository

import (
	"context"
	"time"
)

const expireReservationsSQL = `
	UPDATE redemptions SET status = 'expired', decided_at = expires_at
	WHERE id IN (
		SELECT id FROM redemptions
		WHERE status = 'reserved' AND expires_at <= $1
		ORDER BY expires_at
		LIMIT $2
		FOR UPDATE SKIP LOCKED)`

// ExpireReservations marks up to limit reservations past their expiry as
// expired, skipping any a confirm or cancel is working on.
func ExpireReservations(ctx context.Context, q Querier, now time.Time, limit int) (int64, error) {
	tag, err := q.Exec(ctx, expireReservationsSQL, now, limit)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
