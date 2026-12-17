package routes

import (
	"context"

	redemptionmodels "github.com/Mobtale/mobtale-backend/internal/redemption/models"
	tenancyhandlers "github.com/Mobtale/mobtale-backend/internal/tenancy/handlers"
)

// Hands redemption the partner that tenancy authenticated by its secret.
func redemptionCallerFrom(ctx context.Context) (redemptionmodels.Caller, bool) {
	p, ok := tenancyhandlers.PartnerFrom(ctx)
	if !ok {
		return redemptionmodels.Caller{}, false
	}
	return redemptionmodels.Caller{PublisherID: p.PublisherID, Environment: p.Environment}, true
}
