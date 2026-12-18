package routes

import (
	"context"

	tenancyhandlers "github.com/Mobtale/mobtale-backend/internal/tenancy/handlers"
	webhookmodels "github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// Hands the partner that tenancy authenticated to webhooks, which keeps one
// endpoint per publisher and environment.
func webhookOwnerFrom(ctx context.Context) (webhookmodels.Owner, bool) {
	p, ok := tenancyhandlers.PartnerFrom(ctx)
	if !ok {
		return webhookmodels.Owner{}, false
	}
	return webhookmodels.Owner{PublisherID: p.PublisherID, Environment: p.Environment}, true
}
