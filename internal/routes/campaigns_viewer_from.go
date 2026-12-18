package routes

import (
	"context"

	adminhandlers "github.com/Mobtale/mobtale-backend/internal/admin/handlers"
	campaignmodels "github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

// Hands campaigns the scope of the dashboard user admin authenticated.
func campaignsViewerFrom(ctx context.Context) (campaignmodels.Viewer, bool) {
	actor, ok := adminhandlers.ActorFrom(ctx)
	if !ok {
		return campaignmodels.Viewer{}, false
	}
	return campaignsViewerOf(actor)
}
