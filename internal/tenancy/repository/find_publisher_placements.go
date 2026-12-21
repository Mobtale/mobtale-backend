package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const findPublisherPlacementsSQL = `
	SELECT p.id, p.app_id, p.name, p.gig_types, p.created_at, p.paused_at
	FROM placements p
	JOIN apps a ON a.id = p.app_id
	WHERE a.publisher_id = $1
	ORDER BY p.created_at, p.id`

// FindPublisherPlacements lists the placements of every app a publisher owns, oldest first.
func FindPublisherPlacements(ctx context.Context, q Querier, publisherID string) ([]models.Placement, error) {
	rows, err := q.Query(ctx, findPublisherPlacementsSQL, publisherID)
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
