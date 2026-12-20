package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

const findDailySummariesSQL = `
	SELECT r.day, r.publisher_id, r.app_id, coalesce(a.name, ''), r.environment, coalesce(r.campaign_id, ''), coalesce(c.name, ''),
	       r.name, r.events, r.users, r.sessions
	FROM sdk_event_daily_rollups r
	LEFT JOIN apps a ON a.id = r.app_id
	LEFT JOIN campaigns c ON c.id = r.campaign_id
	WHERE r.day BETWEEN $1::date AND $2::date
	  AND ($3 = '' OR r.publisher_id = $3)
	  AND ($4 = '' OR r.app_id = $4)
	  AND ($5 = '' OR r.campaign_id = $5)
	  AND ($6 = '' OR r.environment = $6)
	  AND ($7 = '' OR r.campaign_id IN (SELECT id FROM campaigns WHERE brand_id = $7))
	ORDER BY r.day, r.publisher_id, r.app_id, r.environment, r.campaign_id NULLS FIRST, r.name`

func FindDailySummaries(ctx context.Context, q Querier, f models.SummaryFilter) ([]models.DailySummary, error) {
	rows, err := q.Query(ctx, findDailySummariesSQL, f.From, f.To, f.PublisherID, f.AppID, f.CampaignID, f.Environment, f.BrandID)
	if err != nil {
		return nil, err
	}
	summaries, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.DailySummary, error) {
		var s models.DailySummary
		err := row.Scan(&s.Day, &s.PublisherID, &s.AppID, &s.AppName, &s.Environment, &s.CampaignID, &s.CampaignName, &s.Name, &s.Events, &s.Users, &s.Sessions)
		s.Day = time.Date(s.Day.Year(), s.Day.Month(), s.Day.Day(), 0, 0, 0, 0, time.UTC)
		return s, err
	})
	if err != nil {
		return nil, err
	}
	return summaries, nil
}
