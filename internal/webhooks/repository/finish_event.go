package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

const finishEventSQL = `
	UPDATE webhook_events
	SET status = $2, attempts = $3, last_status_code = NULLIF($4, 0), last_error = NULLIF($5, ''), finished_at = $6
	WHERE id = $1 AND status = 'pending'`

// FinishEvent stores an event's last attempt and its final status:
// delivered, failed or skipped.
func FinishEvent(ctx context.Context, q Querier, id, status string, attempts int, a models.Attempt, at time.Time) error {
	_, err := q.Exec(ctx, finishEventSQL, id, status, attempts, a.StatusCode, a.Error, at)
	return err
}
