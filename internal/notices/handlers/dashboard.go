package handlers

import (
	"context"
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
	"github.com/Mobtale/mobtale-backend/internal/notices/services"
)

// Dashboard serves notifications and announcements to dashboard users.
// viewerFrom reports false when the caller has no brand, publisher or
// Mobtale scope, and the request is then refused.
type Dashboard struct {
	notices      *services.Notices
	log          *slog.Logger
	maxBodyBytes int64
	viewerFrom   func(context.Context) (models.Viewer, bool)
}

func NewDashboard(notices *services.Notices, log *slog.Logger, maxBodyBytes int64, viewerFrom func(context.Context) (models.Viewer, bool)) *Dashboard {
	return &Dashboard{notices: notices, log: log, maxBodyBytes: maxBodyBytes, viewerFrom: viewerFrom}
}
