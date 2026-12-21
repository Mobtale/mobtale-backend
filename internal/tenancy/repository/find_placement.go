package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const findPlacementSQL = `
	SELECT id, app_id, name, gig_types, created_at, paused_at FROM placements WHERE id = $1`

func FindPlacement(ctx context.Context, q Querier, id string) (models.Placement, error) {
	var p models.Placement
	err := q.QueryRow(ctx, findPlacementSQL, id).Scan(&p.ID, &p.AppID, &p.Name, &p.GigTypes, &p.CreatedAt, &p.PausedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Placement{}, models.ErrPlacementNotFound
	}
	return p, err
}
