package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const findBrandSQL = `SELECT id, name, category, created_at FROM brands WHERE id = $1`

func FindBrand(ctx context.Context, q Querier, id string) (models.Brand, error) {
	var found models.Brand
	err := q.QueryRow(ctx, findBrandSQL, id).Scan(&found.ID, &found.Name, &found.Category, &found.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Brand{}, models.ErrBrandNotFound
	}
	return found, err
}
