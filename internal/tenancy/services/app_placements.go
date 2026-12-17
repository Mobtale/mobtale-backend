package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// AppPlacements lists an app's placements, oldest first. An unknown app has none.
func (t *Tenancy) AppPlacements(ctx context.Context, appID string) ([]models.Placement, error) {
	placements, err := repository.FindAppPlacements(ctx, t.pool, appID)
	if err != nil {
		return nil, fmt.Errorf("list placements: %w", err)
	}
	return placements, nil
}
