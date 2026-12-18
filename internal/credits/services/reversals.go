package services

import (
	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
)

// Reversals takes back what verified engagements paid, for fraud, a brand's
// refund or a mistake. Only the ledger writes.
type Reversals struct {
	ledger       *ledgerservices.Ledger
	settings     models.Settings
	reservations models.Reservations
	locks        models.WalletLocks
}

func NewReversals(ledger *ledgerservices.Ledger, settings models.Settings, reservations models.Reservations, locks models.WalletLocks) *Reversals {
	return &Reversals{ledger: ledger, settings: settings, reservations: reservations, locks: locks}
}
