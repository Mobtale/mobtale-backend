package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

const advisoryLockSQL = `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`

// LockPartnerUser holds the user's decisioning lock until the transaction
// ends.
func LockPartnerUser(ctx context.Context, q Querier, partnerUserID string) error {
	_, err := q.Exec(ctx, advisoryLockSQL, models.UserLockKeyPrefix+partnerUserID)
	return err
}
