package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

const insertRedemptionSQL = `
	INSERT INTO redemptions (id, publisher_id, environment, partner_user_id, order_ref, amount_credits, amount_paise,
	                         created_at, expires_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	ON CONFLICT (publisher_id, environment, order_ref) DO NOTHING`

// InsertRedemption reports false when the order was reserved before.
func InsertRedemption(ctx context.Context, q Querier, r models.Redemption) (bool, error) {
	tag, err := q.Exec(ctx, insertRedemptionSQL, r.ID, r.PublisherID, r.Environment, r.PartnerUserID, r.OrderRef,
		r.AmountCredits, r.AmountPaise, r.CreatedAt, r.ExpiresAt)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
