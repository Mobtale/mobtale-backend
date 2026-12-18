package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
)

// Credits owns users' partner-scoped wallets: it pays verified engagements
// into them and reads their balance and history. Only the ledger writes.
type Credits struct {
	ledger       *ledgerservices.Ledger
	settings     models.Settings
	reservations models.Reservations
}

// NewCredits takes nil reservations until redemption exists; nothing is
// reserved then.
func NewCredits(ledger *ledgerservices.Ledger, settings models.Settings, reservations models.Reservations) *Credits {
	return &Credits{ledger: ledger, settings: settings, reservations: reservations}
}

// Settings returns what the credit is called and worth, for responses.
func (c *Credits) Settings() models.Settings {
	return c.settings
}

func (c *Credits) reservedPaise(ctx context.Context, partnerUserID string) (int64, error) {
	if c.reservations == nil {
		return 0, nil
	}
	return c.reservations.ReservedPaise(ctx, partnerUserID)
}
