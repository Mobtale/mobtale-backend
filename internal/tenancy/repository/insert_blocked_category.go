package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const insertBlockedCategorySQL = `
	INSERT INTO publisher_blocked_categories (publisher_id, category)
	VALUES ($1, $2)
	ON CONFLICT (publisher_id, category) DO NOTHING`

const blockedCategoryPublisherFK = "publisher_blocked_categories_publisher_id_fkey"

// Blocking a category that is already blocked changes nothing.
func InsertBlockedCategory(ctx context.Context, q Querier, publisherID, category string) error {
	_, err := q.Exec(ctx, insertBlockedCategorySQL, publisherID, category)
	if isForeignKeyViolationOn(err, blockedCategoryPublisherFK) {
		return models.ErrPublisherNotFound
	}
	return err
}
