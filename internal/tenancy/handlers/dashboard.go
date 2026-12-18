package handlers

import (
	"context"
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

// Dashboard serves a publisher's own dashboard users the brands they block.
// publisherFrom names the caller's publisher; it reports false when the
// caller is not a publisher, and the request is then refused.
type Dashboard struct {
	tenancy       *services.Tenancy
	log           *slog.Logger
	publisherFrom func(context.Context) (string, bool)
}

func NewDashboard(tenancy *services.Tenancy, log *slog.Logger, publisherFrom func(context.Context) (string, bool)) *Dashboard {
	return &Dashboard{tenancy: tenancy, log: log, publisherFrom: publisherFrom}
}
