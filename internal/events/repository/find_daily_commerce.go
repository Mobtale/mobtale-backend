package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

const findDailyCommerceSQL = `
	SELECT (decided_at AT TIME ZONE $3)::date AS day,
	       count(*)::bigint,
	       count(order_total_paise)::bigint,
	       coalesce(sum(order_total_paise), 0)::bigint,
	       coalesce(sum(amount_paise), 0)::bigint,
	       coalesce(sum(amount_paise) FILTER (WHERE order_total_paise IS NOT NULL), 0)::bigint
	FROM redemptions
	WHERE publisher_id = $4 AND status = 'confirmed' AND decided_at >= $1 AND decided_at < $2
	  AND ($5 = '' OR environment = $5)
	GROUP BY 1
	ORDER BY 1`

func FindDailyCommerce(ctx context.Context, q Querier, f models.SummaryFilter, days models.DayRange, zone string) ([]models.DayCommerce, error) {
	rows, err := q.Query(ctx, findDailyCommerceSQL, days.Start, days.End, zone, f.PublisherID, f.Environment)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.DayCommerce, error) {
		var d models.DayCommerce
		c := &d.Counts
		err := row.Scan(&d.Day, &c.Confirmed, &c.OrdersWithTotal, &c.OrderTotalPaise, &c.RedeemedPaise, &c.RedeemedOnTotalledPaise)
		d.Day = time.Date(d.Day.Year(), d.Day.Month(), d.Day.Day(), 0, 0, 0, 0, time.UTC)
		return d, err
	})
}
