package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// PublisherAppsWithPlacements lists a publisher's apps, oldest first, each
// with its placements, oldest first. An unknown publisher has no apps.
func (t *Tenancy) PublisherAppsWithPlacements(ctx context.Context, publisherID string) ([]models.AppWithPlacements, error) {
	apps, err := repository.FindPublisherApps(ctx, t.pool, publisherID)
	if err != nil {
		return nil, fmt.Errorf("list apps: %w", err)
	}
	placements, err := repository.FindPublisherPlacements(ctx, t.pool, publisherID)
	if err != nil {
		return nil, fmt.Errorf("list placements: %w", err)
	}
	byApp := make(map[string][]models.Placement, len(apps))
	for _, p := range placements {
		byApp[p.AppID] = append(byApp[p.AppID], p)
	}
	result := make([]models.AppWithPlacements, 0, len(apps))
	for _, a := range apps {
		own := byApp[a.ID]
		if own == nil {
			own = []models.Placement{}
		}
		result = append(result, models.AppWithPlacements{App: a, Placements: own})
	}
	return result, nil
}
