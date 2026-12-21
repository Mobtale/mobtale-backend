package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	payoutmodels "github.com/Mobtale/mobtale-backend/internal/payouts/models"
	payoutservices "github.com/Mobtale/mobtale-backend/internal/payouts/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
)

// Payout history is a dashboard list, so it shares the admin page sizes. A
// recorded payout is told to the publisher's dashboard.
func NewPayouts(pool *pgxpool.Pool, admin config.Admin) *payoutservices.Payouts {
	return payoutservices.NewPayouts(pool, ledgerservices.NewLedger(pool), PayoutNotifications{Notices: NewNotices(pool, admin)}, payoutmodels.Settings{
		PageSizeDefault: admin.PageSizeDefault,
		PageSizeMax:     admin.PageSizeMax,
	})
}
