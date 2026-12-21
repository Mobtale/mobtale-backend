package app

import (
	"context"
	"errors"

	decisioningmodels "github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	tenancymodels "github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

// DecisioningPlacements hands tenancy's placements, brand names and
// publishers' blocked brands to decisioning.
type DecisioningPlacements struct {
	Tenancy *tenancyservices.Tenancy
}

func (d DecisioningPlacements) Placement(ctx context.Context, id string) (decisioningmodels.Placement, error) {
	p, err := d.Tenancy.GetPlacement(ctx, id)
	if errors.Is(err, tenancymodels.ErrPlacementNotFound) {
		return decisioningmodels.Placement{}, decisioningmodels.ErrPlacementNotFound
	}
	if err != nil {
		return decisioningmodels.Placement{}, err
	}
	return decisioningmodels.Placement{ID: p.ID, AppID: p.AppID, GigTypes: p.GigTypes, Paused: p.PausedAt != nil}, nil
}

func (d DecisioningPlacements) BrandNames(ctx context.Context, ids []string) (map[string]string, error) {
	return d.Tenancy.BrandNames(ctx, ids)
}

func (d DecisioningPlacements) BlockedBrandIDs(ctx context.Context, publisherID string) ([]string, error) {
	return d.Tenancy.BlockedBrandIDs(ctx, publisherID)
}
