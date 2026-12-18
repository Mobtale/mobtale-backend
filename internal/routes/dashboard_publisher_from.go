package routes

import (
	"context"

	adminhandlers "github.com/Mobtale/mobtale-backend/internal/admin/handlers"
)

// Hands publisher-only dashboard routes the publisher of the dashboard user
// admin authenticated.
func dashboardPublisherFrom(ctx context.Context) (string, bool) {
	actor, ok := adminhandlers.ActorFrom(ctx)
	if !ok {
		return "", false
	}
	return dashboardPublisherOf(actor)
}
