package repository

import "context"

const deleteBlockedCategorySQL = `
	DELETE FROM publisher_blocked_categories WHERE publisher_id = $1 AND category = $2`

func DeleteBlockedCategory(ctx context.Context, q Querier, publisherID, category string) error {
	_, err := q.Exec(ctx, deleteBlockedCategorySQL, publisherID, category)
	return err
}
