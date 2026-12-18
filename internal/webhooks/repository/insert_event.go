package repository

import (
	"context"
	"time"
)

const insertEventSQL = `
	INSERT INTO webhook_events (id, publisher_id, environment, type, dedupe_key, body, created_at, next_attempt_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
	ON CONFLICT (dedupe_key) DO NOTHING`

// InsertEvent writes an outbox row, due at once. A dedupe key already
// written is left as it is.
func InsertEvent(ctx context.Context, q Querier, id, publisherID, environment, eventType, dedupeKey string, body []byte, now time.Time) error {
	_, err := q.Exec(ctx, insertEventSQL, id, publisherID, environment, eventType, dedupeKey, string(body), now)
	return err
}
