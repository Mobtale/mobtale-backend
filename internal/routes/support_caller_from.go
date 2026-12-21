package routes

import (
	"context"

	adminhandlers "github.com/Mobtale/mobtale-backend/internal/admin/handlers"
	supportmodels "github.com/Mobtale/mobtale-backend/internal/support/models"
)

// Hands support the dashboard user admin authenticated.
func supportCallerFrom(ctx context.Context) (supportmodels.Caller, bool) {
	actor, ok := adminhandlers.ActorFrom(ctx)
	if !ok {
		return supportmodels.Caller{}, false
	}
	return supportCallerOf(actor)
}
