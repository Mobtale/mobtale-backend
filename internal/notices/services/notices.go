package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
)

// Notices holds what dashboard users are told: notifications about their own
// brand or publisher, and Mobtale's announcements.
type Notices struct {
	pool     *pgxpool.Pool
	settings models.Settings
}

func NewNotices(pool *pgxpool.Pool, settings models.Settings) *Notices {
	return &Notices{pool: pool, settings: settings}
}
