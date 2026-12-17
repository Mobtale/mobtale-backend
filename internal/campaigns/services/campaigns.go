package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
)

type Campaigns struct {
	pool     *pgxpool.Pool
	ledger   *ledgerservices.Ledger
	settings models.Settings
}

func NewCampaigns(pool *pgxpool.Pool, ledger *ledgerservices.Ledger, settings models.Settings) *Campaigns {
	return &Campaigns{pool: pool, ledger: ledger, settings: settings}
}
