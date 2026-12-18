package handlers

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

// ActorFrom is the caller that Require let through.
func ActorFrom(ctx context.Context) (models.Actor, bool) {
	actor, ok := ctx.Value(actorContextKey{}).(models.Actor)
	return actor, ok
}
