package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

const findRedemptionSQL = `SELECT ` + redemptionColumns + ` FROM redemptions WHERE id = $1`

func FindRedemption(ctx context.Context, q Querier, id string) (models.Redemption, error) {
	return scanRedemption(q.QueryRow(ctx, findRedemptionSQL, id))
}
