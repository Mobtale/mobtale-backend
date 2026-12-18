package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

const lockRedemptionSQL = `SELECT ` + redemptionColumns + ` FROM redemptions WHERE id = $1 FOR UPDATE`

// LockRedemption holds a redemption until the transaction ends, so a confirm
// and a cancel of it run one after the other.
func LockRedemption(ctx context.Context, q Querier, id string) (models.Redemption, error) {
	return scanRedemption(q.QueryRow(ctx, lockRedemptionSQL, id))
}
