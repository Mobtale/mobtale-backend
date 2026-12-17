package repository

import (
	"context"
	"time"
)

const reservedPaiseSQL = `
	SELECT coalesce(sum(amount_paise), 0)::bigint FROM redemptions
	WHERE partner_user_id = $1 AND status = 'reserved' AND expires_at > $2`

// ReservedPaise sums the user's reservations that still hold credits at now.
func ReservedPaise(ctx context.Context, q Querier, partnerUserID string, now time.Time) (int64, error) {
	var paise int64
	err := q.QueryRow(ctx, reservedPaiseSQL, partnerUserID, now).Scan(&paise)
	return paise, err
}
