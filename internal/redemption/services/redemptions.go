package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

// Redemptions lets a partner spend a user's credits on an order: reserve
// them, then confirm (spent through the ledger) or cancel. Reservations that
// are neither expire on their own.
type Redemptions struct {
	pool     *pgxpool.Pool
	users    models.Users
	wallet   models.Wallet
	settings models.Settings
}

func NewRedemptions(pool *pgxpool.Pool, users models.Users, wallet models.Wallet, settings models.Settings) *Redemptions {
	return &Redemptions{pool: pool, users: users, wallet: wallet, settings: settings}
}
