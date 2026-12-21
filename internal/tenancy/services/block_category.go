package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/rules"
)

// BlockCategory keeps every brand of a category out of a publisher's apps
// from the next ad request on, and returns the publisher's blocked categories.
func (t *Tenancy) BlockCategory(ctx context.Context, publisherID, category string) ([]models.BlockedCategory, error) {
	if !rules.IsBrandCategory(category) {
		return nil, models.ErrInvalidCategory
	}
	if err := repository.InsertBlockedCategory(ctx, t.pool, publisherID, category); err != nil {
		return nil, fmt.Errorf("block category: %w", err)
	}
	return t.BlockedCategories(ctx, publisherID)
}
