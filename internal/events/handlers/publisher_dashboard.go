package handlers

import (
	"context"
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/events/services"
)

// PublisherDashboard serves publisher users views of their own apps only.
// publisherFrom names the caller's publisher; it reports false when the
// caller is not a publisher, and the request is then refused.
type PublisherDashboard struct {
	events        *services.Events
	log           *slog.Logger
	publisherFrom func(context.Context) (string, bool)
}

func NewPublisherDashboard(events *services.Events, log *slog.Logger, publisherFrom func(context.Context) (string, bool)) *PublisherDashboard {
	return &PublisherDashboard{events: events, log: log, publisherFrom: publisherFrom}
}
