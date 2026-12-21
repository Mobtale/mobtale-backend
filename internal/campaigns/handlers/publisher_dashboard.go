package handlers

import (
	"context"
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/services"
)

// PublisherDashboard serves a publisher's dashboard users the campaigns that
// target their placements. publisherFrom names the caller's publisher; it
// reports false when the caller is not a publisher, and the request is then refused.
type PublisherDashboard struct {
	campaigns     *services.Campaigns
	log           *slog.Logger
	publisherFrom func(context.Context) (string, bool)
}

func NewPublisherDashboard(campaigns *services.Campaigns, log *slog.Logger, publisherFrom func(context.Context) (string, bool)) *PublisherDashboard {
	return &PublisherDashboard{campaigns: campaigns, log: log, publisherFrom: publisherFrom}
}
