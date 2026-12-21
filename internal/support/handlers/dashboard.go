package handlers

import (
	"context"
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
	"github.com/Mobtale/mobtale-backend/internal/support/services"
)

// Dashboard serves support tickets to dashboard users. callerFrom reports
// false when the caller has no brand, publisher or Mobtale scope, and the
// request is then refused.
type Dashboard struct {
	support      *services.Support
	log          *slog.Logger
	maxBodyBytes int64
	callerFrom   func(context.Context) (models.Caller, bool)
}

func NewDashboard(support *services.Support, log *slog.Logger, maxBodyBytes int64, callerFrom func(context.Context) (models.Caller, bool)) *Dashboard {
	return &Dashboard{support: support, log: log, maxBodyBytes: maxBodyBytes, callerFrom: callerFrom}
}
