package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const insertPlacementSQL = `
	INSERT INTO placements (id, app_id, name, gig_types)
	VALUES ($1, $2, $3, $4)
	RETURNING created_at`

func InsertPlacement(ctx context.Context, q Querier, placement models.Placement) (models.Placement, error) {
	err := q.QueryRow(ctx, insertPlacementSQL, placement.ID, placement.AppID, placement.Name, placement.GigTypes).Scan(&placement.CreatedAt)
	if isForeignKeyViolation(err) {
		return models.Placement{}, models.ErrAppNotFound
	}
	return placement, err
}
