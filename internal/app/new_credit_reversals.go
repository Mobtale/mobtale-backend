package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	creditservices "github.com/Mobtale/mobtale-backend/internal/credits/services"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	redemptionservices "github.com/Mobtale/mobtale-backend/internal/redemption/services"
)

// NewCreditReversals takes the wallet lock and reads reservations through
// redemption, so a reversal never takes credits an open reservation holds.
func NewCreditReversals(pool *pgxpool.Pool, credits *creditservices.Credits, redemptions *redemptionservices.Redemptions) *creditservices.Reversals {
	return creditservices.NewReversals(ledgerservices.NewLedger(pool), credits.Settings(), &CreditReservations{Redemptions: redemptions}, redemptions)
}
