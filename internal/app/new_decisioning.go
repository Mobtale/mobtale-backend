package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	campaignservices "github.com/Mobtale/mobtale-backend/internal/campaigns/services"
	decisioningmodels "github.com/Mobtale/mobtale-backend/internal/decisioning/models"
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
	placements := DecisioningPlacements{Tenancy: tenancy}
	return decisioningservices.NewDecisioning(pool, DecisioningCampaigns{Campaigns: campaigns}, placements, placements, decisioningmodels.Settings{
		MaxGigs:                cfg.Decisioning.MaxGigs,
		DeliveryTTL:            cfg.Decisioning.DeliveryTTL,
		EmptyRetryAfter:        cfg.Decisioning.EmptyRetryAfter,
		PacingSlackBasisPoints: int64(cfg.Decisioning.PacingSlackBasisPoints),
		DayLocation:            cfg.Campaigns.DayLocation,
		SigningKey:             []byte(cfg.Decisioning.SigningKey),
	})
}
