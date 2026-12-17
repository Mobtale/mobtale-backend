package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

// Counts sessions in the window ending now and how long until the oldest
// leaves it, using the database clock.
func countRecentSessions(ctx context.Context, q Querier, sql, id string, window time.Duration) (models.RecentSessions, error) {
	var count int
	var freesUpInMicros int64
	if err := q.QueryRow(ctx, sql, id, window.Microseconds()).Scan(&count, &freesUpInMicros); err != nil {
		return models.RecentSessions{}, err
	}
	return models.RecentSessions{Count: count, FreesUpIn: time.Duration(freesUpInMicros) * time.Microsecond}, nil
}
