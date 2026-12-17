package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// BlockedBrandIDs lists the brands a publisher does not want in its apps,
// sorted by id.
func (t *Tenancy) BlockedBrandIDs(ctx context.Context, publisherID string) ([]string, error) {
	exists, err := repository.PublisherExists(ctx, t.pool, publisherID)
	if err != nil {
		return nil, fmt.Errorf("find publisher: %w", err)
	}
	if !exists {
		return nil, models.ErrPublisherNotFound
	}
	ids, err := repository.FindBlockedBrandIDs(ctx, t.pool, publisherID)
	if err != nil {
		return nil, fmt.Errorf("list blocked brands: %w", err)
	}
	return ids, nil
}
