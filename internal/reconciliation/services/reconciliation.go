package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/reconciliation/models"
)

// Reconciliation checks, read-only, that engagements and redemptions agree
// with the ledger payments and spends they caused. It reads other modules'
// tables and never writes.
type Reconciliation struct {
	pool     *pgxpool.Pool
	links    models.LedgerLinks
	settings models.Settings
}

func NewReconciliation(pool *pgxpool.Pool, links models.LedgerLinks, settings models.Settings) *Reconciliation {
	return &Reconciliation{pool: pool, links: links, settings: settings}
}
