package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

const countRecentEventsSQL = `
	SELECT count(*), coalesce(min(received_at), now())
	FROM sdk_events
	WHERE session_id = $1 AND received_at > now() - $2::bigint * interval '1 microsecond'`

func CountRecentEvents(ctx context.Context, q Querier, sessionID string, window time.Duration) (models.RecentEvents, error) {
	var recent models.RecentEvents
	err := q.QueryRow(ctx, countRecentEventsSQL, sessionID, window.Microseconds()).Scan(&recent.Count, &recent.Oldest)
	return recent, err
}
