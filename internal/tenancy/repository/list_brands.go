package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const listBrandsSQL = `
	SELECT id, name, category, created_at FROM brands
	WHERE id > $1
	ORDER BY id
	LIMIT $2`

func ListBrands(ctx context.Context, q Querier, after string, limit int) ([]models.Brand, error) {
	rows, err := q.Query(ctx, listBrandsSQL, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	brands := []models.Brand{}
	for rows.Next() {
		var b models.Brand
		if err := rows.Scan(&b.ID, &b.Name, &b.Category, &b.CreatedAt); err != nil {
			return nil, err
		}
		brands = append(brands, b)
	}
	return brands, rows.Err()
}
