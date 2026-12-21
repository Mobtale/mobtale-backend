package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// SetPublisherPlacementPaused pauses or resumes one of the publisher's own
// placements; a paused placement gets no gigs from the next ad request on.
func (t *Tenancy) SetPublisherPlacementPaused(ctx context.Context, publisherID, placementID string, paused bool) (models.Placement, error) {
	placement, err := repository.FindPlacement(ctx, t.pool, placementID)
	if err != nil {
		return models.Placement{}, err
	}
	if err := t.requirePublisherApp(ctx, publisherID, placement.AppID); err != nil {
		if errors.Is(err, models.ErrAppNotFound) {
			return models.Placement{}, models.ErrPlacementNotFound
		}
		return models.Placement{}, err
	}
	updated, err := repository.SetPlacementPaused(ctx, t.pool, placementID, paused)
	if err != nil {
		return models.Placement{}, fmt.Errorf("set placement paused: %w", err)
	}
	return updated, nil
}
