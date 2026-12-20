package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
)

type Campaigns struct {
	pool       *pgxpool.Pool
	ledger     *ledgerservices.Ledger
	placements models.PlacementLookup
	// notifier is nil when webhooks are off.
	notifier models.StopNotifier
	held     models.HeldBudget
	settings models.Settings
}

func NewCampaigns(pool *pgxpool.Pool, ledger *ledgerservices.Ledger, placements models.PlacementLookup, notifier models.StopNotifier, held models.HeldBudget, settings models.Settings) *Campaigns {
	return &Campaigns{pool: pool, ledger: ledger, placements: placements, notifier: notifier, held: held, settings: settings}
}
