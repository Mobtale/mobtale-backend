package routes

import (
	"context"

	sessionmodels "github.com/Mobtale/mobtale-backend/internal/session/models"
	tenancyhandlers "github.com/Mobtale/mobtale-backend/internal/tenancy/handlers"
)

// Hands the partner that tenancy authenticated to the session module.
func sessionPartnerFrom(ctx context.Context) (sessionmodels.Partner, bool) {
	p, ok := tenancyhandlers.PartnerFrom(ctx)
	if !ok {
		return sessionmodels.Partner{}, false
	}
	return sessionmodels.Partner{
		PublisherID:  p.PublisherID,
		AppID:        p.AppID,
		CredentialID: p.CredentialID,
		Environment:  p.Environment,
	}, true
}
