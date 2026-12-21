package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const findAppPlacementsSQL = `
	SELECT id, app_id, name, gig_types, created_at, paused_at FROM placements
	WHERE app_id = $1
	ORDER BY created_at, id`

// FindAppPlacements lists an app's placements, oldest first.
func FindAppPlacements(ctx context.Context, q Querier, appID string) ([]models.Placement, error) {
	rows, err := q.Query(ctx, findAppPlacementsSQL, appID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	placements := []models.Placement{}
	for rows.Next() {
		var p models.Placement
		if err := rows.Scan(&p.ID, &p.AppID, &p.Name, &p.GigTypes, &p.CreatedAt, &p.PausedAt); err != nil {
			return nil, err
		}
		placements = append(placements, p)
	}
	return placements, rows.Err()
}
