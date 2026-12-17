package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// BlockBrand keeps a brand's gigs out of a publisher's apps from the next ad
// request on, and returns the publisher's blocked brands.
func (t *Tenancy) BlockBrand(ctx context.Context, publisherID, brandID string) ([]string, error) {
	if err := repository.InsertBlockedBrand(ctx, t.pool, publisherID, brandID); err != nil {
		return nil, fmt.Errorf("block brand: %w", err)
	}
	return t.BlockedBrandIDs(ctx, publisherID)
}
