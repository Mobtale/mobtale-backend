package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// Webhooks keeps the outbox: other modules write events in their own
// transactions, and the worker sends them, signed, to each publisher's
// endpoint until the partner answers 2xx or the attempts run out. Delivery
// is at least once; partners dedupe on the event id.
type Webhooks struct {
	pool     *pgxpool.Pool
	sender   models.Sender
	settings models.Settings
}

func NewWebhooks(pool *pgxpool.Pool, sender models.Sender, settings models.Settings) *Webhooks {
	return &Webhooks{pool: pool, sender: sender, settings: settings}
}
