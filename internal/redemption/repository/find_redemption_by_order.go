package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

const findRedemptionByOrderSQL = `
	SELECT ` + redemptionColumns + ` FROM redemptions
	WHERE publisher_id = $1 AND environment = $2 AND order_ref = $3`

func FindRedemptionByOrder(ctx context.Context, q Querier, c models.Caller, orderRef string) (models.Redemption, error) {
	return scanRedemption(q.QueryRow(ctx, findRedemptionByOrderSQL, c.PublisherID, c.Environment, orderRef))
}
