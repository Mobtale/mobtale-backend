package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// Days are already business days in sdk_daily_users.
const findDailyActiveUsersSQL = `
	SELECT day, count(DISTINCT partner_user_id)
	FROM sdk_daily_users
	WHERE publisher_id = $1 AND day BETWEEN $2::date AND $3::date
	  AND ($4 = '' OR app_id = $4) AND ($5 = '' OR environment = $5)
	GROUP BY day
	ORDER BY day`

func FindDailyActiveUsers(ctx context.Context, q Querier, f models.SummaryFilter) ([]models.DayCount, error) {
	rows, err := q.Query(ctx, findDailyActiveUsersSQL, f.PublisherID, f.From, f.To, f.AppID, f.Environment)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.DayCount, error) {
		var d models.DayCount
		err := row.Scan(&d.Day, &d.Count)
		d.Day = time.Date(d.Day.Year(), d.Day.Month(), d.Day.Day(), 0, 0, 0, 0, time.UTC)
		return d, err
	})
}
