package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
)

// A nil after starts at the newest.
const listPayoutsSQL = `
	SELECT id, publisher_id, payout_ref, amount_paise, created_at
	FROM publisher_payouts
	WHERE publisher_id = $1
	  AND ($2::timestamptz IS NULL OR (created_at, id) < ($2::timestamptz, $3::text))
	ORDER BY created_at DESC, id DESC
	LIMIT $4`

// Newest first.
func ListPayouts(ctx context.Context, q Querier, publisherID string, after *models.PageCursor, limit int) ([]models.Payout, error) {
	var afterAt *time.Time
	var afterID string
	if after != nil {
		afterAt, afterID = &after.CreatedAt, after.ID
	}
	rows, err := q.Query(ctx, listPayoutsSQL, publisherID, afterAt, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	payouts := []models.Payout{}
	for rows.Next() {
		var p models.Payout
		if err := rows.Scan(&p.ID, &p.PublisherID, &p.PayoutRef, &p.AmountPaise, &p.CreatedAt); err != nil {
			return nil, err
		}
		payouts = append(payouts, p)
	}
	return payouts, rows.Err()
}
