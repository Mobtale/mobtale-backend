package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	campaignservices "github.com/Mobtale/mobtale-backend/internal/campaigns/services"
	decisioningservices "github.com/Mobtale/mobtale-backend/internal/decisioning/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

// NewDecisioning is nil when no delivery signing key is set: the API then
// serves no ad requests rather than signing with a made-up key.
func NewDecisioning(pool *pgxpool.Pool, tenancy *tenancyservices.Tenancy, campaigns *campaignservices.Campaigns, cfg config.Config) *decisioningservices.Decisioning {
	if cfg.Decisioning.SigningKey == "" {
		return nil
	}
	return newDecisioningService(pool, tenancy, campaigns, cfg)
}
