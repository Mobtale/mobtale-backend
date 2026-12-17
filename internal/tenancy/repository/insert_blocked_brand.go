package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const insertBlockedBrandSQL = `
	INSERT INTO publisher_blocked_brands (publisher_id, brand_id)
	VALUES ($1, $2)
	ON CONFLICT (publisher_id, brand_id) DO NOTHING`

const (
	blockedBrandPublisherFK = "publisher_blocked_brands_publisher_id_fkey"
	blockedBrandBrandFK     = "publisher_blocked_brands_brand_id_fkey"
)

// Blocking a brand that is already blocked changes nothing.
func InsertBlockedBrand(ctx context.Context, q Querier, publisherID, brandID string) error {
	_, err := q.Exec(ctx, insertBlockedBrandSQL, publisherID, brandID)
	switch {
	case isForeignKeyViolationOn(err, blockedBrandPublisherFK):
		return models.ErrPublisherNotFound
	case isForeignKeyViolationOn(err, blockedBrandBrandFK):
		return models.ErrBrandNotFound
	}
	return err
}
