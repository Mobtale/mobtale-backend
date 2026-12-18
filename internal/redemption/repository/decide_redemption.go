package repository

import (
	"context"
	"time"
)

const decideRedemptionSQL = `
	UPDATE redemptions SET status = $2, decided_at = $3
	WHERE id = $1 AND status = 'reserved'`

// DecideRedemption moves a reserved redemption to confirmed, cancelled or
// expired. Callers hold the row's lock.
func DecideRedemption(ctx context.Context, q Querier, id, status string, at time.Time) error {
	_, err := q.Exec(ctx, decideRedemptionSQL, id, status, at)
	return err
}
