package repository

import "context"

const findPlacementPublishersSQL = `
	SELECT p.id, a.publisher_id FROM placements p JOIN apps a ON a.id = p.app_id
	WHERE p.id = ANY($1::text[])`

// FindPlacementPublishers maps each placement to its app's publisher. Ids
// that do not exist are left out.
func FindPlacementPublishers(ctx context.Context, q Querier, ids []string) (map[string]string, error) {
	rows, err := q.Query(ctx, findPlacementPublishersSQL, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	publishers := make(map[string]string, len(ids))
	for rows.Next() {
		var placementID, publisherID string
		if err := rows.Scan(&placementID, &publisherID); err != nil {
			return nil, err
		}
		publishers[placementID] = publisherID
	}
	return publishers, rows.Err()
}
