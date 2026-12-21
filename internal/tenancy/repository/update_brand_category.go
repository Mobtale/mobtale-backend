package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const updateBrandCategorySQL = `UPDATE brands SET category = $2 WHERE id = $1`

func UpdateBrandCategory(ctx context.Context, q Querier, brandID, category string) error {
	tag, err := q.Exec(ctx, updateBrandCategorySQL, brandID, category)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return models.ErrBrandNotFound
	}
	return nil
}
