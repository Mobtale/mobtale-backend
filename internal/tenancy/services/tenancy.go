package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

type Tenancy struct {
	pool     *pgxpool.Pool
	settings models.Settings
}

func NewTenancy(pool *pgxpool.Pool, settings models.Settings) *Tenancy {
	return &Tenancy{pool: pool, settings: settings}
}
