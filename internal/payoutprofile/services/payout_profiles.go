package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
)

// PayoutProfiles keeps each publisher's bank and tax details, the numbers
// sealed with the configured key.
type PayoutProfiles struct {
	pool     *pgxpool.Pool
	notifier models.ProfileNotifier
	settings models.Settings
}

func NewPayoutProfiles(pool *pgxpool.Pool, notifier models.ProfileNotifier, settings models.Settings) *PayoutProfiles {
	return &PayoutProfiles{pool: pool, notifier: notifier, settings: settings}
}
