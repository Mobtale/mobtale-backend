package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const findBlockedBrandsSQL = `
	SELECT b.id, b.name, b.category, pb.created_at
	FROM publisher_blocked_brands pb
	JOIN brands b ON b.id = pb.brand_id
	WHERE pb.publisher_id = $1
	ORDER BY b.name, b.id`

func FindBlockedBrands(ctx context.Context, q Querier, publisherID string) ([]models.BlockedBrand, error) {
	rows, err := q.Query(ctx, findBlockedBrandsSQL, publisherID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	brands := []models.BlockedBrand{}
	for rows.Next() {
		var b models.BlockedBrand
		if err := rows.Scan(&b.BrandID, &b.Name, &b.Category, &b.BlockedAt); err != nil {
			return nil, err
		}
		brands = append(brands, b)
	}
	return brands, rows.Err()
}
