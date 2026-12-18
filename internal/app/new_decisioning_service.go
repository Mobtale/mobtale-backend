package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	campaignservices "github.com/Mobtale/mobtale-backend/internal/campaigns/services"
	decisioningmodels "github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	decisioningservices "github.com/Mobtale/mobtale-backend/internal/decisioning/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

// newDecisioningService builds decisioning whether or not a signing key is
// set; the worker's log cleanup needs no key.
func newDecisioningService(pool *pgxpool.Pool, tenancy *tenancyservices.Tenancy, campaigns *campaignservices.Campaigns, cfg config.Config) *decisioningservices.Decisioning {
	placements := DecisioningPlacements{Tenancy: tenancy}
	return decisioningservices.NewDecisioning(pool, DecisioningCampaigns{Campaigns: campaigns}, placements, placements, DecisioningControl{Admin: NewAdmin(pool, cfg.Admin)}, decisioningmodels.Settings{
		MaxGigs:                        cfg.Decisioning.MaxGigs,
		DeliveryTTL:                    cfg.Decisioning.DeliveryTTL,
		EmptyRetryAfter:                cfg.Decisioning.EmptyRetryAfter,
		PacingSlackBasisPoints:         int64(cfg.Decisioning.PacingSlackBasisPoints),
		DayLocation:                    cfg.Campaigns.DayLocation,
		SigningKey:                     []byte(cfg.Decisioning.SigningKey),
		UserDailyCompletionCap:         cfg.Decisioning.UserDailyCompletionCap,
		UserCampaignDailyCompletionCap: cfg.Decisioning.UserCampaignDailyCompletionCap,
		RateWindow:                     cfg.Decisioning.RateWindow,
		RequestLimit:                   cfg.Decisioning.RequestLimit,
	})
}
