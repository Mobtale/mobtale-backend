package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

// Pausing a paused placement keeps when it was first paused.
const setPlacementPausedSQL = `
	UPDATE placements SET paused_at = CASE WHEN $2 THEN coalesce(paused_at, now()) END
	WHERE id = $1
	RETURNING id, app_id, name, gig_types, created_at, paused_at`

func SetPlacementPaused(ctx context.Context, q Querier, placementID string, paused bool) (models.Placement, error) {
	var p models.Placement
	err := q.QueryRow(ctx, setPlacementPausedSQL, placementID, paused).Scan(&p.ID, &p.AppID, &p.Name, &p.GigTypes, &p.CreatedAt, &p.PausedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Placement{}, models.ErrPlacementNotFound
	}
	return p, err
}
