package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func applyMigration(ctx context.Context, pool *pgxpool.Pool, version, body string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", migrationLockID); err != nil {
		return err
	}

	var applied bool
	if err := tx.QueryRow(ctx, selectMigrationApplied, version).Scan(&applied); err != nil {
		return err
	}
	if applied {
		return nil
	}

	if _, err := tx.Exec(ctx, body); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, insertMigrationVersion, version); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
