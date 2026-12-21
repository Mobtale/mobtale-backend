package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// UnblockCategory lets a category back into a publisher's apps, and returns
// the publisher's blocked categories. Brands it blocks by name stay blocked.
func (t *Tenancy) UnblockCategory(ctx context.Context, publisherID, category string) ([]models.BlockedCategory, error) {
	if err := repository.DeleteBlockedCategory(ctx, t.pool, publisherID, category); err != nil {
		return nil, fmt.Errorf("unblock category: %w", err)
	}
	return t.BlockedCategories(ctx, publisherID)
}
