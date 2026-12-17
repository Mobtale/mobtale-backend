package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const insertBrandSQL = `
	INSERT INTO brands (id, name)
	VALUES ($1, $2)
	RETURNING created_at`

func InsertBrand(ctx context.Context, q Querier, brand models.Brand) (models.Brand, error) {
	err := q.QueryRow(ctx, insertBrandSQL, brand.ID, brand.Name).Scan(&brand.CreatedAt)
	return brand, err
}
