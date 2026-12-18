package handlers

import (
	"context"
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/services"
)

// Dashboard serves dashboard users the event reports their role may see.
// viewerFrom names the caller's scope; it reports false when the request
// has no caller whose scope is known, and the request is then refused.
type Dashboard struct {
	events     *services.Events
	log        *slog.Logger
	viewerFrom func(context.Context) (models.Viewer, bool)
}

func NewDashboard(events *services.Events, log *slog.Logger, viewerFrom func(context.Context) (models.Viewer, bool)) *Dashboard {
	return &Dashboard{events: events, log: log, viewerFrom: viewerFrom}
}
