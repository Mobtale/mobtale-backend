package repository

import "context"

const findBrandNamesSQL = `
	SELECT id, name FROM brands WHERE id = ANY($1::text[])`

// Ids that do not exist are left out of the result.
func FindBrandNames(ctx context.Context, q Querier, ids []string) (map[string]string, error) {
	rows, err := q.Query(ctx, findBrandNamesSQL, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := make(map[string]string, len(ids))
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		names[id] = name
	}
	return names, rows.Err()
}
