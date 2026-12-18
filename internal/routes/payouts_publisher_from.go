package routes

import (
	"context"

	adminhandlers "github.com/Mobtale/mobtale-backend/internal/admin/handlers"
)

// Hands payouts the publisher of the dashboard user admin authenticated.
func payoutsPublisherFrom(ctx context.Context) (string, bool) {
	actor, ok := adminhandlers.ActorFrom(ctx)
	if !ok {
		return "", false
	}
	return payoutsPublisherOf(actor)
}
