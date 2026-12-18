package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	payoutservices "github.com/Mobtale/mobtale-backend/internal/payouts/services"
)

func NewPayouts(pool *pgxpool.Pool) *payoutservices.Payouts {
	return payoutservices.NewPayouts(pool, ledgerservices.NewLedger(pool))
}
