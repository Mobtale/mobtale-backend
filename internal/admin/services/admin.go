package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

// Admin signs in dashboard users, keeps the audit log of admin changes and
// starts and clears the emergency stop.
type Admin struct {
	pool     *pgxpool.Pool
	settings models.Settings
}

func NewAdmin(pool *pgxpool.Pool, settings models.Settings) *Admin {
	return &Admin{pool: pool, settings: settings}
}
