package handlers

import (
	"context"
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/services"
)

// Dashboard serves dashboard users the campaigns their role may see.
// viewerFrom names the caller's scope; it reports false when the caller may
// not see campaigns, and the request is then refused.
type Dashboard struct {
	campaigns  *services.Campaigns
	log        *slog.Logger
	viewerFrom func(context.Context) (models.Viewer, bool)
}

func NewDashboard(campaigns *services.Campaigns, log *slog.Logger, viewerFrom func(context.Context) (models.Viewer, bool)) *Dashboard {
	return &Dashboard{campaigns: campaigns, log: log, viewerFrom: viewerFrom}
}
