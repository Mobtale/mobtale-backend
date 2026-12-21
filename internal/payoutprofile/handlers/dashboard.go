package handlers

import (
	"context"
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/services"
)

// Dashboard serves a publisher's own payout details to its team. editorFrom
// reports false when the caller belongs to no publisher.
type Dashboard struct {
	profiles     *services.PayoutProfiles
	log          *slog.Logger
	maxBodyBytes int64
	editorFrom   func(context.Context) (models.Editor, bool)
}

func NewDashboard(profiles *services.PayoutProfiles, log *slog.Logger, maxBodyBytes int64, editorFrom func(context.Context) (models.Editor, bool)) *Dashboard {
	return &Dashboard{profiles: profiles, log: log, maxBodyBytes: maxBodyBytes, editorFrom: editorFrom}
}
