package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

type Events struct {
	pool        *pgxpool.Pool
	deliveries  models.DeliveryChecker
	engagements models.EngagementChecker
	settings    models.Settings
}

// NewEvents takes nil engagements when verification is off.
func NewEvents(pool *pgxpool.Pool, deliveries models.DeliveryChecker, engagements models.EngagementChecker, settings models.Settings) *Events {
	return &Events{pool: pool, deliveries: deliveries, engagements: engagements, settings: settings}
}
