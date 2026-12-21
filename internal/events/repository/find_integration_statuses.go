package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

const findIntegrationStatusesSQL = `
	WITH latest AS (
		SELECT DISTINCT ON (app_id, environment, platform) app_id, environment, platform, sdk_version, received_at
		FROM sdk_events
		WHERE publisher_id = $1
		ORDER BY app_id, environment, platform, received_at DESC, id DESC
	), recent AS (
		SELECT app_id, environment, platform, count(*)::bigint AS events
		FROM sdk_events
		WHERE publisher_id = $1 AND received_at >= $2
		GROUP BY app_id, environment, platform
	)
	SELECT l.app_id, coalesce(a.name, ''), l.environment, l.platform, l.sdk_version, l.received_at, coalesce(r.events, 0)
	FROM latest l
	LEFT JOIN recent r USING (app_id, environment, platform)
	LEFT JOIN apps a ON a.id = l.app_id
	ORDER BY l.app_id, l.environment, l.platform`

func FindIntegrationStatuses(ctx context.Context, q Querier, publisherID string, recentSince time.Time) ([]models.IntegrationStatus, error) {
	rows, err := q.Query(ctx, findIntegrationStatusesSQL, publisherID, recentSince)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.IntegrationStatus, error) {
		var s models.IntegrationStatus
		err := row.Scan(&s.AppID, &s.AppName, &s.Environment, &s.Platform, &s.SDKVersion, &s.LastEventAt, &s.RecentEvents)
		return s, err
	})
}
