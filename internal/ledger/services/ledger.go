package services

import "github.com/jackc/pgx/v5/pgxpool"

// The only writer of ledger tables.
type Ledger struct {
	pool *pgxpool.Pool
}

func NewLedger(pool *pgxpool.Pool) *Ledger {
	return &Ledger{pool: pool}
}
