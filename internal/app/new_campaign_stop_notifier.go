package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	campaignmodels "github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

// A stopped campaign always reaches the publishers' dashboards, and their
// webhooks too when webhooks are on.
func NewCampaignStopNotifier(pool *pgxpool.Pool, tenancy *tenancyservices.Tenancy, cfg config.Config) campaignmodels.StopNotifier {
	fanout := CampaignStopFanout{CampaignStopNotifications{Notices: NewNotices(pool, cfg.Admin), Tenancy: tenancy}}
	if webhooks := NewCampaignStopNotices(NewWebhooks(pool, cfg)); webhooks != nil {
		fanout = append(fanout, webhooks)
	}
	return fanout
}
