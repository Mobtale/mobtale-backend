package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
)

const findPayoutSQL = `
	SELECT id, publisher_id, payout_ref, amount_paise, created_at
	FROM publisher_payouts
	WHERE publisher_id = $1 AND payout_ref = $2`

func FindPayout(ctx context.Context, q Querier, publisherID, payoutRef string) (models.Payout, error) {
	var p models.Payout
	err := q.QueryRow(ctx, findPayoutSQL, publisherID, payoutRef).Scan(&p.ID, &p.PublisherID, &p.PayoutRef, &p.AmountPaise, &p.CreatedAt)
	return p, err
}
