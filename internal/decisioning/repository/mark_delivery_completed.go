package repository

import (
	"context"
	"time"
)

const markDeliveryCompletedSQL = `
	UPDATE deliveries SET completed_at = $2 WHERE id = $1 AND completed_at IS NULL`

// MarkDeliveryCompleted reports false when the delivery was already completed.
func MarkDeliveryCompleted(ctx context.Context, q Querier, deliveryID string, at time.Time) (bool, error) {
	tag, err := q.Exec(ctx, markDeliveryCompletedSQL, deliveryID, at)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
