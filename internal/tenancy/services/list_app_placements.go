package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

// ListAppPlacements lists an app's placements, oldest first, and says when the app is unknown.
func (t *Tenancy) ListAppPlacements(ctx context.Context, appID string) ([]models.Placement, error) {
	if err := t.requireApp(ctx, appID); err != nil {
		return nil, err
	}
	return t.AppPlacements(ctx, appID)
}
