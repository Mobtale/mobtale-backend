package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

const findEngagementByDeliverySQL = `SELECT ` + engagementColumns + ` FROM engagements WHERE delivery_id = $1`

func FindEngagementByDelivery(ctx context.Context, q Querier, deliveryID string) (models.Engagement, error) {
	return scanEngagement(q.QueryRow(ctx, findEngagementByDeliverySQL, deliveryID))
}
