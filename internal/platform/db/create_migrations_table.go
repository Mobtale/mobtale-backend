package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// CREATE TABLE IF NOT EXISTS is not safe when two sessions run it at once on
// a fresh database (one fails on the catalog's unique index), so it takes the
// same lock as the migrations.
func createMigrationsTable(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", migrationLockID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, createSchemaMigrationsTable); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
