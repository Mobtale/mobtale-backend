package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	creditrules "github.com/Mobtale/mobtale-backend/internal/credits/rules"
	decisioningservices "github.com/Mobtale/mobtale-backend/internal/decisioning/services"
	eventmodels "github.com/Mobtale/mobtale-backend/internal/events/models"
	eventservices "github.com/Mobtale/mobtale-backend/internal/events/services"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	verificationservices "github.com/Mobtale/mobtale-backend/internal/verification/services"
)

// NewEvents takes decisioning to check deliveryIds and verification to check
// engagementIds; either may be nil, and then no event links to one.
func NewEvents(pool *pgxpool.Pool, decisioning *decisioningservices.Decisioning, verification *verificationservices.Verification, cfg config.Config) *eventservices.Events {
	var engagements eventmodels.EngagementChecker
	if verification != nil {
		engagements = EventsEngagements{Verification: verification}
	}
	return eventservices.NewEvents(pool, EventsDeliveries{Decisioning: decisioning}, engagements, eventmodels.Settings{
		MaxBatchEvents:          cfg.Events.MaxBatchEvents,
		MaxPropertiesBytes:      cfg.Events.MaxPropertiesBytes,
		MaxPropertyKeys:         cfg.Events.MaxPropertyKeys,
		MaxPropertyStringLength: cfg.Events.MaxPropertyStringLength,
		RateWindow:              cfg.Events.RateWindow,
		SessionLimit:            cfg.Events.SessionLimit,
		DayLocation:             cfg.Campaigns.DayLocation,
		MaxSummaryDays:          cfg.Events.MaxSummaryDays,
		IntegrationRecentWindow: cfg.Events.IntegrationRecentWindow,
		EarningsLedger: eventmodels.EarningsLedger{
			EngagementKeyPrefix: creditrules.EngagementKey(""),
			PayableAccountType:  ledgermodels.AccountPublisherPayable,
		},
		PageSizeDefault: cfg.Admin.PageSizeDefault,
		PageSizeMax:     cfg.Admin.PageSizeMax,
	})
}
