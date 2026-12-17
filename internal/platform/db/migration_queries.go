package db

// Serialises API and worker when both start against the same database.
const migrationLockID int64 = 727274

const createSchemaMigrationsTable = `
	CREATE TABLE IF NOT EXISTS schema_migrations (
		version    TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`

const selectMigrationApplied = `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`

const insertMigrationVersion = `INSERT INTO schema_migrations (version) VALUES ($1)`
