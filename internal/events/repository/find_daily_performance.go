package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// Each step of the funnel is counted on its own day in the business time zone
// ($3): a delivery when it was made, an impression when the server received
// it, an engagement when it started and again when it was verified or
// rejected. Reversed
// engagements stay verified with reversed_at set; they are refunded, so they
// add nothing to spend.
const findDailyPerformanceSQL = `
	SELECT r.day, r.publisher_id, r.app_id, coalesce(a.name, ''), r.environment, r.campaign_id, coalesce(c.name, ''),
	       r.served, r.impressions, r.starts, r.verified, r.reversed, r.rejected, r.spent_paise
	FROM (
	SELECT day, publisher_id, app_id, environment, campaign_id,
	       sum(served)::bigint AS served, sum(impressions)::bigint AS impressions, sum(starts)::bigint AS starts,
	       sum(verified)::bigint AS verified, sum(reversed)::bigint AS reversed, sum(rejected)::bigint AS rejected,
	       sum(spent_paise)::bigint AS spent_paise
	FROM (
		SELECT (created_at AT TIME ZONE $3)::date AS day, publisher_id, app_id, environment, campaign_id,
		       1::bigint AS served, 0::bigint AS impressions, 0::bigint AS starts,
		       0::bigint AS verified, 0::bigint AS reversed, 0::bigint AS rejected, 0::bigint AS spent_paise
		FROM deliveries
		WHERE created_at >= $1 AND created_at < $2
		UNION ALL
		SELECT day, publisher_id, app_id, environment, campaign_id, 0, events, 0, 0, 0, 0, 0
		FROM sdk_event_daily_rollups
		WHERE name = 'gig_impression' AND campaign_id IS NOT NULL AND day BETWEEN $4::date AND $5::date
		UNION ALL
		SELECT (started_at AT TIME ZONE $3)::date, publisher_id, app_id, environment, campaign_id, 0, 0, 1, 0, 0, 0, 0
		FROM engagements
		WHERE started_at >= $1 AND started_at < $2
		UNION ALL
		SELECT (completed_at AT TIME ZONE $3)::date, publisher_id, app_id, environment, campaign_id, 0, 0, 0,
		       CASE WHEN reversed_at IS NULL THEN 1 ELSE 0 END,
		       CASE WHEN reversed_at IS NULL THEN 0 ELSE 1 END,
		       0,
		       CASE WHEN reversed_at IS NULL THEN price_paise ELSE 0 END
		FROM engagements
		WHERE status = 'verified' AND completed_at >= $1 AND completed_at < $2
		UNION ALL
		SELECT (completed_at AT TIME ZONE $3)::date, publisher_id, app_id, environment, campaign_id, 0, 0, 0, 0, 0, 1, 0
		FROM engagements
		WHERE status = 'rejected' AND completed_at >= $1 AND completed_at < $2
	) AS funnel
	WHERE ($6 = '' OR publisher_id = $6)
	  AND ($7 = '' OR app_id = $7)
	  AND ($8 = '' OR campaign_id = $8)
	  AND ($9 = '' OR environment = $9)
	  AND ($10 = '' OR campaign_id IN (SELECT id FROM campaigns WHERE brand_id = $10))
	GROUP BY day, publisher_id, app_id, environment, campaign_id
	) AS r
	LEFT JOIN apps a ON a.id = r.app_id
	LEFT JOIN campaigns c ON c.id = r.campaign_id
	ORDER BY r.day, r.publisher_id, r.app_id, r.environment, r.campaign_id`

func FindDailyPerformance(ctx context.Context, q Querier, f models.SummaryFilter, days models.DayRange, zone string) ([]models.DailyPerformance, error) {
	rows, err := q.Query(ctx, findDailyPerformanceSQL, days.Start, days.End, zone, days.FirstDay, days.LastDay,
		f.PublisherID, f.AppID, f.CampaignID, f.Environment, f.BrandID)
	if err != nil {
		return nil, err
	}
	found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.DailyPerformance, error) {
		var p models.DailyPerformance
		c := &p.Counts
		err := row.Scan(&p.Day, &p.PublisherID, &p.AppID, &p.AppName, &p.Environment, &p.CampaignID, &p.CampaignName,
			&c.Served, &c.Impressions, &c.Starts, &c.Verified, &c.Reversed, &c.Rejected, &c.SpentPaise)
		p.Day = time.Date(p.Day.Year(), p.Day.Month(), p.Day.Day(), 0, 0, 0, 0, time.UTC)
		return p, err
	})
	if err != nil {
		return nil, err
	}
	return found, nil
}
