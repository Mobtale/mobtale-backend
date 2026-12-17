package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	decisioningservices "github.com/Mobtale/mobtale-backend/internal/decisioning/services"
	eventmodels "github.com/Mobtale/mobtale-backend/internal/events/models"
	eventservices "github.com/Mobtale/mobtale-backend/internal/events/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
)

// NewEvents takes decisioning to check deliveryIds; it may be nil.
func NewEvents(pool *pgxpool.Pool, decisioning *decisioningservices.Decisioning, cfg config.Config) *eventservices.Events {
	return eventservices.NewEvents(pool, EventsDeliveries{Decisioning: decisioning}, eventmodels.Settings{
		MaxBatchEvents:          cfg.Events.MaxBatchEvents,
		MaxPropertiesBytes:      cfg.Events.MaxPropertiesBytes,
		MaxPropertyKeys:         cfg.Events.MaxPropertyKeys,
		MaxPropertyStringLength: cfg.Events.MaxPropertyStringLength,
		RateWindow:              cfg.Events.RateWindow,
		SessionLimit:            cfg.Events.SessionLimit,
		DayLocation:             cfg.Campaigns.DayLocation,
		MaxSummaryDays:          cfg.Events.MaxSummaryDays,
	})
}
