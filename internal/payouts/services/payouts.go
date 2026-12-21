package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
)

// Payouts records money sent to publishers for what their users earned and
// takes it out of what Mobtale owes them. Only the ledger moves money.
type Payouts struct {
	pool     *pgxpool.Pool
	ledger   *ledgerservices.Ledger
	notifier models.PayoutNotifier
	settings models.Settings
}

// A nil notifier tells no one.
func NewPayouts(pool *pgxpool.Pool, ledger *ledgerservices.Ledger, notifier models.PayoutNotifier, settings models.Settings) *Payouts {
	return &Payouts{pool: pool, ledger: ledger, notifier: notifier, settings: settings}
}
