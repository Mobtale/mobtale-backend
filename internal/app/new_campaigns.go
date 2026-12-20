package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	campaignmodels "github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	campaignservices "github.com/Mobtale/mobtale-backend/internal/campaigns/services"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

// The API and the worker build campaigns the same way.
func newCampaigns(pool *pgxpool.Pool, tenancy *tenancyservices.Tenancy, cfg config.Config) *campaignservices.Campaigns {
	notices := NewCampaignStopNotices(NewWebhooks(pool, cfg))
	return campaignservices.NewCampaigns(pool, ledgerservices.NewLedger(pool), tenancy, notices, CampaignHeldBudget{}, campaignmodels.Settings{
		CreditValuePaise: cfg.Credits.ValuePaise,
		DayLocation:      cfg.Campaigns.DayLocation,
		PageSizeDefault:  cfg.Admin.PageSizeDefault,
		PageSizeMax:      cfg.Admin.PageSizeMax,
	})
}
