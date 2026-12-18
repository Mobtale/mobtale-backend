package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
)

const insertPayoutSQL = `
	INSERT INTO publisher_payouts (id, publisher_id, payout_ref, amount_paise, created_at)
	VALUES ($1, $2, $3, $4, $5)
	ON CONFLICT (publisher_id, payout_ref) DO NOTHING`

// InsertPayout reports whether the row was written; false means the
// publisher already has a payout with that reference. It waits for a
// concurrent insert of the same reference to finish first. An unknown
// publisher is ErrPublisherNotFound.
func InsertPayout(ctx context.Context, q Querier, p models.Payout) (bool, error) {
	tag, err := q.Exec(ctx, insertPayoutSQL, p.ID, p.PublisherID, p.PayoutRef, p.AmountPaise, p.CreatedAt)
	if isForeignKeyViolation(err) {
		return false, models.ErrPublisherNotFound
	}
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
