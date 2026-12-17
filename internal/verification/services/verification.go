package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

// Verification records gig starts and decides completions. The server
// decides: the SDK's clock and claims are never trusted for credits.
type Verification struct {
	pool       *pgxpool.Pool
	deliveries models.DeliverySource
	campaigns  models.CampaignSource
	wallet     models.Wallet
	// notifier may be nil.
	notifier models.Notifier
	settings models.Settings
}

func NewVerification(pool *pgxpool.Pool, deliveries models.DeliverySource, campaigns models.CampaignSource, wallet models.Wallet, notifier models.Notifier, settings models.Settings) *Verification {
	return &Verification{pool: pool, deliveries: deliveries, campaigns: campaigns, wallet: wallet, notifier: notifier, settings: settings}
}
