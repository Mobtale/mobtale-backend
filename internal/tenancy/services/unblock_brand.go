package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// UnblockBrand lets a brand's gigs back into a publisher's apps, and returns
// the publisher's blocked brands.
func (t *Tenancy) UnblockBrand(ctx context.Context, publisherID, brandID string) ([]string, error) {
	if err := repository.DeleteBlockedBrand(ctx, t.pool, publisherID, brandID); err != nil {
		return nil, fmt.Errorf("unblock brand: %w", err)
	}
	return t.BlockedBrandIDs(ctx, publisherID)
}
