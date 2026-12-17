package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

type Sessions struct {
	pool     *pgxpool.Pool
	settings models.Settings
}

func NewSessions(pool *pgxpool.Pool, settings models.Settings) *Sessions {
	return &Sessions{pool: pool, settings: settings}
}
