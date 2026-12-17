package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

const retryEventSQL = `
	UPDATE webhook_events
	SET attempts = $2, last_status_code = NULLIF($3, 0), last_error = NULLIF($4, ''), next_attempt_at = $5
	WHERE id = $1 AND status = 'pending'`

// RetryEvent stores a failed attempt and when to try again.
func RetryEvent(ctx context.Context, q Querier, id string, attempts int, a models.Attempt, retryAt time.Time) error {
	_, err := q.Exec(ctx, retryEventSQL, id, attempts, a.StatusCode, a.Error, retryAt)
	return err
}
