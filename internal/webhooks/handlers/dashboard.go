package handlers

import (
	"context"
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/services"
)

// Dashboard serves a publisher's own dashboard users where its webhooks go.
// publisherFrom names the caller's publisher; it reports false when the
// caller is not a publisher, and the request is then refused.
type Dashboard struct {
	webhooks      *services.Webhooks
	log           *slog.Logger
	maxBodyBytes  int64
	publisherFrom func(context.Context) (string, bool)
}

func NewDashboard(webhooks *services.Webhooks, log *slog.Logger, maxBodyBytes int64, publisherFrom func(context.Context) (string, bool)) *Dashboard {
	return &Dashboard{webhooks: webhooks, log: log, maxBodyBytes: maxBodyBytes, publisherFrom: publisherFrom}
}
