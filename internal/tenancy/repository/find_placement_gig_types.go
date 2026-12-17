package repository

import "context"

const findPlacementGigTypesSQL = `
	SELECT id, gig_types FROM placements WHERE id = ANY($1::text[])`

// Ids that do not exist are left out of the result.
func FindPlacementGigTypes(ctx context.Context, q Querier, ids []string) (map[string][]string, error) {
	rows, err := q.Query(ctx, findPlacementGigTypesSQL, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	gigTypes := make(map[string][]string, len(ids))
	for rows.Next() {
		var id string
		var types []string
		if err := rows.Scan(&id, &types); err != nil {
			return nil, err
		}
		gigTypes[id] = types
	}
	return gigTypes, rows.Err()
}
