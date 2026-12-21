package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// A request counts on the day decisioning made it, in the business time zone
// ($3); a gig served counts on the day its delivery was made. A decision
// with no empty reason handed out at least one gig.
const findDailyDeliverySQL = `
	SELECT r.day, r.app_id, coalesce(a.name, ''), r.placement_id, coalesce(p.name, ''), r.environment,
	       r.requests, r.filled, r.no_gigs, r.daily_cap, r.paused, r.served
	FROM (
	SELECT day, app_id, placement_id, environment,
	       sum(requests)::bigint AS requests, sum(filled)::bigint AS filled, sum(no_gigs)::bigint AS no_gigs,
	       sum(daily_cap)::bigint AS daily_cap, sum(paused)::bigint AS paused, sum(served)::bigint AS served
	FROM (
		SELECT (created_at AT TIME ZONE $3)::date AS day, app_id, placement_id, environment,
		       1 AS requests,
		       CASE WHEN empty_reason IS NULL THEN 1 ELSE 0 END AS filled,
		       CASE WHEN empty_reason = 'NO_GIGS' THEN 1 ELSE 0 END AS no_gigs,
		       CASE WHEN empty_reason = 'DAILY_CAP_REACHED' THEN 1 ELSE 0 END AS daily_cap,
		       CASE WHEN empty_reason = 'PAUSED' THEN 1 ELSE 0 END AS paused,
		       0 AS served
		FROM ad_decisions
		WHERE publisher_id = $4 AND created_at >= $1 AND created_at < $2
		UNION ALL
		SELECT (created_at AT TIME ZONE $3)::date, app_id, placement_id, environment, 0, 0, 0, 0, 0, 1
		FROM deliveries
		WHERE publisher_id = $4 AND created_at >= $1 AND created_at < $2
	) AS requests
	WHERE ($5 = '' OR app_id = $5)
	  AND ($6 = '' OR environment = $6)
	GROUP BY day, app_id, placement_id, environment
	) AS r
	LEFT JOIN apps a ON a.id = r.app_id
	LEFT JOIN placements p ON p.id = r.placement_id
	ORDER BY r.day, r.app_id, r.placement_id, r.environment`

func FindDailyDelivery(ctx context.Context, q Querier, f models.SummaryFilter, days models.DayRange, zone string) ([]models.DailyDelivery, error) {
	rows, err := q.Query(ctx, findDailyDeliverySQL, days.Start, days.End, zone, f.PublisherID, f.AppID, f.Environment)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.DailyDelivery, error) {
		var d models.DailyDelivery
		c := &d.Counts
		err := row.Scan(&d.Day, &d.AppID, &d.AppName, &d.PlacementID, &d.PlacementName, &d.Environment,
			&c.Requests, &c.Filled, &c.NoGigs, &c.DailyCapReached, &c.Paused, &c.Served)
		d.Day = time.Date(d.Day.Year(), d.Day.Month(), d.Day.Day(), 0, 0, 0, 0, time.UTC)
		return d, err
	})
}
