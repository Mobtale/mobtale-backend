package routes

import (
	"context"

	adminhandlers "github.com/Mobtale/mobtale-backend/internal/admin/handlers"
	eventmodels "github.com/Mobtale/mobtale-backend/internal/events/models"
)

// Hands events the report scope of the dashboard user admin authenticated.
func eventsViewerFrom(ctx context.Context) (eventmodels.Viewer, bool) {
	actor, ok := adminhandlers.ActorFrom(ctx)
	if !ok {
		return eventmodels.Viewer{}, false
	}
	return eventsViewerOf(actor)
}
