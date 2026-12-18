package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// ListPublisherApps lists a publisher's apps, oldest first.
func (t *Tenancy) ListPublisherApps(ctx context.Context, publisherID string) ([]models.App, error) {
	exists, err := repository.PublisherExists(ctx, t.pool, publisherID)
	if err != nil {
		return nil, fmt.Errorf("check publisher: %w", err)
	}
	if !exists {
		return nil, models.ErrPublisherNotFound
	}
	apps, err := repository.FindPublisherApps(ctx, t.pool, publisherID)
	if err != nil {
		return nil, fmt.Errorf("list apps: %w", err)
	}
	return apps, nil
}
