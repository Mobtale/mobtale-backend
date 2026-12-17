package repository

import (
	"context"
	"time"
)

const holdDeliverySQL = `
	UPDATE deliveries SET held_until = greatest(coalesce(held_until, $2), $2)
	WHERE id = $1 AND completed_at IS NULL`

// HoldDelivery keeps an open delivery's price held until at least until.
func HoldDelivery(ctx context.Context, q Querier, deliveryID string, until time.Time) error {
	_, err := q.Exec(ctx, holdDeliverySQL, deliveryID, until)
	return err
}
