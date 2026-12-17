package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

const lockRollupSQL = `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`

// LockRollup lets one worker rebuild summaries at a time; it holds until the
// transaction ends.
func LockRollup(ctx context.Context, q Querier) error {
	_, err := q.Exec(ctx, lockRollupSQL, models.RollupLockKey)
	return err
}
