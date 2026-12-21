package routes

import (
	"context"

	adminhandlers "github.com/Mobtale/mobtale-backend/internal/admin/handlers"
	noticemodels "github.com/Mobtale/mobtale-backend/internal/notices/models"
)

// Hands notices the scope of the dashboard user admin authenticated.
func noticesViewerFrom(ctx context.Context) (noticemodels.Viewer, bool) {
	actor, ok := adminhandlers.ActorFrom(ctx)
	if !ok {
		return noticemodels.Viewer{}, false
	}
	return noticesViewerOf(actor)
}
