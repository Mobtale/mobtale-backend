package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	creditservices "github.com/Mobtale/mobtale-backend/internal/credits/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	redemptionservices "github.com/Mobtale/mobtale-backend/internal/redemption/services"
	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
)

// NewWallet builds credits and redemption together: redemption spends
// through credits, and credits subtracts what redemption holds. notices
// may be nil.
func NewWallet(pool *pgxpool.Pool, sessions *sessionservices.Sessions, notices *WebhookNotices, cfg config.Config) (*creditservices.Credits, *redemptionservices.Redemptions) {
	reservations := &CreditReservations{}
	credits := NewCredits(pool, cfg, reservations)
	redemptions := NewRedemptions(pool, sessions, credits, notices, cfg)
	reservations.Redemptions = redemptions
	return credits, redemptions
}
