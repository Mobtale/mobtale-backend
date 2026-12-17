package app

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	creditmodels "github.com/Mobtale/mobtale-backend/internal/credits/models"
	creditservices "github.com/Mobtale/mobtale-backend/internal/credits/services"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	redemptionservices "github.com/Mobtale/mobtale-backend/internal/redemption/services"
	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
)

// hoursPerDay turns MOBTALE_CREDIT_EXPIRE_AFTER_DAYS into a duration.
const hoursPerDay = 24 * time.Hour

// NewCreditExpiry is nil when credits never expire. It takes the wallet lock
// and reads reservations through redemption, so it never expires credits an
// open reservation holds.
func NewCreditExpiry(pool *pgxpool.Pool, sessions *sessionservices.Sessions, redemptions *redemptionservices.Redemptions, cfg config.Config) *creditservices.Expiry {
	days := cfg.Credits.ExpireAfterDays
	if days == nil || *days <= 0 {
		return nil
	}
	return creditservices.NewExpiry(pool, ledgerservices.NewLedger(pool), creditmodels.Settings{
		CreditValuePaise: cfg.Credits.ValuePaise,
		ExpireAfter:      time.Duration(*days) * hoursPerDay,
	}, &CreditReservations{Redemptions: redemptions}, CreditWalletScopes{Sessions: sessions}, redemptions)
}
