package repository

import "context"

const deleteBlockedBrandSQL = `
	DELETE FROM publisher_blocked_brands WHERE publisher_id = $1 AND brand_id = $2`

// Unblocking a brand that is not blocked changes nothing.
func DeleteBlockedBrand(ctx context.Context, q Querier, publisherID, brandID string) error {
	_, err := q.Exec(ctx, deleteBlockedBrandSQL, publisherID, brandID)
	return err
}
