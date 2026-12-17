package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

const lockSessionSQL = `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`

// LockSession holds until the transaction ends.
func LockSession(ctx context.Context, q Querier, sessionID string) error {
	_, err := q.Exec(ctx, lockSessionSQL, models.SessionLockKeyPrefix+sessionID)
	return err
}
