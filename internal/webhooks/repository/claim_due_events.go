package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

const claimDueEventsSQL = `
	UPDATE webhook_events SET next_attempt_at = $2
	WHERE id IN (
		SELECT id FROM webhook_events
		WHERE status = 'pending' AND next_attempt_at <= $1
		ORDER BY next_attempt_at, created_at
		LIMIT $3
		FOR UPDATE SKIP LOCKED)
	RETURNING id, publisher_id, environment, type, body::text, attempts`

// ClaimDueEvents takes up to limit events that are due and pushes them to
// leaseUntil, so another worker leaves them alone while they are sent. If
// this worker dies mid-send, they come up again after the lease.
func ClaimDueEvents(ctx context.Context, q Querier, now, leaseUntil time.Time, limit int) ([]models.Event, error) {
	rows, err := q.Query(ctx, claimDueEventsSQL, now, leaseUntil, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []models.Event
	for rows.Next() {
		var e models.Event
		var body string
		if err := rows.Scan(&e.ID, &e.PublisherID, &e.Environment, &e.Type, &body, &e.Attempts); err != nil {
			return nil, err
		}
		e.Body = []byte(body)
		events = append(events, e)
	}
	return events, rows.Err()
}
