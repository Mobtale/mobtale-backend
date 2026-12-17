package app

import (
	"context"
	"errors"

	decisioningmodels "github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	tenancymodels "github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

// DecisioningPlacements hands tenancy's placements and brand names to
// decisioning.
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
	return decisioningmodels.Placement{ID: p.ID, AppID: p.AppID, GigTypes: p.GigTypes}, nil
}

func (d DecisioningPlacements) BrandNames(ctx context.Context, ids []string) (map[string]string, error) {
	return d.Tenancy.BrandNames(ctx, ids)
}
