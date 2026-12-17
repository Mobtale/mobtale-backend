package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
)

const findBlockedBrandIDsSQL = `
	SELECT brand_id FROM publisher_blocked_brands WHERE publisher_id = $1 ORDER BY brand_id`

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
