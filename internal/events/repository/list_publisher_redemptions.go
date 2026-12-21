package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// A nil after ($4) starts at the newest.
const listPublisherRedemptionsSQL = `
	SELECT id, order_ref, environment, amount_credits, amount_paise, order_total_paise, status, created_at, decided_at
	FROM redemptions
	WHERE publisher_id = $1
	  AND ($2 = '' OR status = $2)
	  AND ($3 = '' OR environment = $3)
	  AND ($4::timestamptz IS NULL OR (created_at, id) < ($4::timestamptz, $5::text))
	ORDER BY created_at DESC, id DESC
	LIMIT $6`

func ListPublisherRedemptions(ctx context.Context, q Querier, f models.TransactionFilter, after *models.PageCursor, limit int) ([]models.PublisherRedemption, error) {
	var afterAt *time.Time
	var afterID string
	if after != nil {
		afterAt, afterID = &after.At, after.ID
	}
	rows, err := q.Query(ctx, listPublisherRedemptionsSQL, f.PublisherID, f.Status, f.Environment, afterAt, afterID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.PublisherRedemption, error) {
		var r models.PublisherRedemption
		err := row.Scan(&r.ID, &r.OrderRef, &r.Environment, &r.AmountCredits, &r.AmountPaise, &r.OrderTotalPaise, &r.Status, &r.CreatedAt, &r.DecidedAt)
		return r, err
	})
}
