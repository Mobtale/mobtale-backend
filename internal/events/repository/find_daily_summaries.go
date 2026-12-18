package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

const findDailySummariesSQL = `
	SELECT day, publisher_id, app_id, environment, coalesce(campaign_id, ''), name, events, users, sessions
	FROM sdk_event_daily_rollups
	WHERE day BETWEEN $1::date AND $2::date
	  AND ($3 = '' OR publisher_id = $3)
	  AND ($4 = '' OR app_id = $4)
	  AND ($5 = '' OR campaign_id = $5)
	  AND ($6 = '' OR environment = $6)
	  AND ($7 = '' OR campaign_id IN (SELECT id FROM campaigns WHERE brand_id = $7))
	ORDER BY day, publisher_id, app_id, environment, campaign_id NULLS FIRST, name`

func FindDailySummaries(ctx context.Context, q Querier, f models.SummaryFilter) ([]models.DailySummary, error) {
	rows, err := q.Query(ctx, findDailySummariesSQL, f.From, f.To, f.PublisherID, f.AppID, f.CampaignID, f.Environment, f.BrandID)
	if err != nil {
		return nil, err
	}
	summaries, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.DailySummary, error) {
		var s models.DailySummary
		err := row.Scan(&s.Day, &s.PublisherID, &s.AppID, &s.Environment, &s.CampaignID, &s.Name, &s.Events, &s.Users, &s.Sessions)
		s.Day = time.Date(s.Day.Year(), s.Day.Month(), s.Day.Day(), 0, 0, 0, 0, time.UTC)
		return s, err
	})
	if err != nil {
		return nil, err
	}
	return summaries, nil
}
