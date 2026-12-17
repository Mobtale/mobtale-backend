package app

import (
	"context"

	partnerconfigmodels "github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

// PartnerConfigPlacements hands an app's placements and its publisher's
// blocked brands from tenancy to the partner config.
type PartnerConfigPlacements struct {
	Tenancy *tenancyservices.Tenancy
}

func (p PartnerConfigPlacements) AppPlacements(ctx context.Context, appID string) ([]partnerconfigmodels.Placement, error) {
	found, err := p.Tenancy.AppPlacements(ctx, appID)
	if err != nil {
		return nil, err
	}
	placements := make([]partnerconfigmodels.Placement, 0, len(found))
	for _, placement := range found {
		placements = append(placements, partnerconfigmodels.Placement{ID: placement.ID, Name: placement.Name, GigTypes: placement.GigTypes})
	}
	return placements, nil
}

func (p PartnerConfigPlacements) BlockedBrandIDs(ctx context.Context, publisherID string) ([]string, error) {
	return p.Tenancy.BlockedBrandIDs(ctx, publisherID)
}
