package handlers

import (
	"context"
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/payouts/services"
)

// Dashboard serves a publisher's own dashboard users what it has earned.
// publisherFrom names the caller's publisher; it reports false when the
// caller is not a publisher, and the request is then refused.
type Dashboard struct {
	payouts       *services.Payouts
	log           *slog.Logger
	publisherFrom func(context.Context) (string, bool)
}

func NewDashboard(payouts *services.Payouts, log *slog.Logger, publisherFrom func(context.Context) (string, bool)) *Dashboard {
	return &Dashboard{payouts: payouts, log: log, publisherFrom: publisherFrom}
}
