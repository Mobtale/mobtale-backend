package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
)

// Expiry takes credits that outlived Settings.ExpireAfter out of wallets.
// Live credits' value goes to the publisher's expired credits account until
// it is settled; sandbox credits go back to the sandbox funding.
type Expiry struct {
	pool         *pgxpool.Pool
	ledger       *ledgerservices.Ledger
	settings     models.Settings
	reservations models.Reservations
	scopes       models.WalletScopes
	locks        models.WalletLocks
}

func NewExpiry(pool *pgxpool.Pool, ledger *ledgerservices.Ledger, settings models.Settings, reservations models.Reservations, scopes models.WalletScopes, locks models.WalletLocks) *Expiry {
	return &Expiry{pool: pool, ledger: ledger, settings: settings, reservations: reservations, scopes: scopes, locks: locks}
}
