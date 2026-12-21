package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// A brand is blocked by itself or through its category.
const findBlockedBrandIDsSQL = `
	SELECT brand_id FROM publisher_blocked_brands WHERE publisher_id = $1
	UNION
	SELECT b.id FROM brands b
	JOIN publisher_blocked_categories pc ON pc.category = b.category AND pc.publisher_id = $1
	ORDER BY 1`

func FindBlockedBrandIDs(ctx context.Context, q Querier, publisherID string) ([]string, error) {
	rows, err := q.Query(ctx, findBlockedBrandIDsSQL, publisherID)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if ids == nil {
		ids = []string{}
	}
	return ids, err
}
