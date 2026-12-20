package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// BlockedBrands lists the brands a publisher does not want in its apps, with
// their names, sorted by name.
func (t *Tenancy) BlockedBrands(ctx context.Context, publisherID string) ([]models.BlockedBrand, error) {
	exists, err := repository.PublisherExists(ctx, t.pool, publisherID)
	if err != nil {
		return nil, fmt.Errorf("find publisher: %w", err)
	}
	if !exists {
		return nil, models.ErrPublisherNotFound
	}
	brands, err := repository.FindBlockedBrands(ctx, t.pool, publisherID)
	if err != nil {
		return nil, fmt.Errorf("list blocked brands: %w", err)
	}
	return brands, nil
}
