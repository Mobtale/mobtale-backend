package services

import "github.com/jackc/pgx/v5/pgxpool"

type Tenancy struct {
	pool *pgxpool.Pool
}

func NewTenancy(pool *pgxpool.Pool) *Tenancy {
	return &Tenancy{pool: pool}
}
