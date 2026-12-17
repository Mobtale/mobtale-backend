package routes

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Dependencies struct {
	Pool             *pgxpool.Pool
	ReadinessTimeout time.Duration
}
