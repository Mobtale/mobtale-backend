package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const findBlockedCategoriesSQL = `
	SELECT category, created_at FROM publisher_blocked_categories WHERE publisher_id = $1 ORDER BY category`

func FindBlockedCategories(ctx context.Context, q Querier, publisherID string) ([]models.BlockedCategory, error) {
	rows, err := q.Query(ctx, findBlockedCategoriesSQL, publisherID)
	if err != nil {
		return nil, err
	}
	found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.BlockedCategory, error) {
		var c models.BlockedCategory
		err := row.Scan(&c.Category, &c.BlockedAt)
		return c, err
	})
	if found == nil {
		found = []models.BlockedCategory{}
	}
	return found, err
}
