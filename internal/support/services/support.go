package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

// Support keeps the tickets brands and publishers open with Mobtale.
type Support struct {
	pool     *pgxpool.Pool
	notifier models.Notifier
	settings models.Settings
}

// A nil notifier tells no one.
func NewSupport(pool *pgxpool.Pool, notifier models.Notifier, settings models.Settings) *Support {
	return &Support{pool: pool, notifier: notifier, settings: settings}
}
