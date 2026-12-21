package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// Each day counts in the business time zone ($3): users served a gig that
// day, and users with an engagement verified that day and not reversed since.
const findDailyAudienceSQL = `
	SELECT day, sum(reached)::bigint, sum(verified)::bigint
	FROM (
		SELECT (created_at AT TIME ZONE $3)::date AS day, count(DISTINCT partner_user_id) AS reached, 0 AS verified
		FROM deliveries
		WHERE publisher_id = $4 AND created_at >= $1 AND created_at < $2
		  AND ($5 = '' OR app_id = $5) AND ($6 = '' OR environment = $6) AND ($7 = '' OR campaign_id = $7)
		GROUP BY 1
		UNION ALL
		SELECT (completed_at AT TIME ZONE $3)::date, 0, count(DISTINCT partner_user_id)
		FROM engagements
		WHERE publisher_id = $4 AND status = 'verified' AND reversed_at IS NULL
		  AND completed_at >= $1 AND completed_at < $2
		  AND ($5 = '' OR app_id = $5) AND ($6 = '' OR environment = $6) AND ($7 = '' OR campaign_id = $7)
		GROUP BY 1
	) AS users
	GROUP BY day
	ORDER BY day`

func FindDailyAudience(ctx context.Context, q Querier, f models.SummaryFilter, days models.DayRange, zone string) ([]models.DailyAudience, error) {
	rows, err := q.Query(ctx, findDailyAudienceSQL, days.Start, days.End, zone, f.PublisherID, f.AppID, f.Environment, f.CampaignID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.DailyAudience, error) {
		var d models.DailyAudience
		err := row.Scan(&d.Day, &d.UsersReached, &d.UsersVerified)
		d.Day = time.Date(d.Day.Year(), d.Day.Month(), d.Day.Day(), 0, 0, 0, 0, time.UTC)
		return d, err
	})
}
