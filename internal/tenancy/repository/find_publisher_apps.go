package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const findPublisherAppsSQL = `
	SELECT id, publisher_id, name, platform, created_at FROM apps
	WHERE publisher_id = $1
	ORDER BY created_at, id`

func FindPublisherApps(ctx context.Context, q Querier, publisherID string) ([]models.App, error) {
	rows, err := q.Query(ctx, findPublisherAppsSQL, publisherID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	apps := []models.App{}
	for rows.Next() {
		var a models.App
		if err := rows.Scan(&a.ID, &a.PublisherID, &a.Name, &a.Platform, &a.CreatedAt); err != nil {
			return nil, err
		}
		apps = append(apps, a)
	}
	return apps, rows.Err()
}
