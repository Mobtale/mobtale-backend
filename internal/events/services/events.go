package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

type Events struct {
	pool       *pgxpool.Pool
	deliveries models.DeliveryChecker
	settings   models.Settings
}

func NewEvents(pool *pgxpool.Pool, deliveries models.DeliveryChecker, settings models.Settings) *Events {
	return &Events{pool: pool, deliveries: deliveries, settings: settings}
}
