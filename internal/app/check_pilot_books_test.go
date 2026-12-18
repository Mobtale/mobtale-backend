package app

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
)

// The passing case runs in CI's pilot job against the API's own database.
func TestCheckPilotBooksFailsWhenTheDatabaseCannotBeRead(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), "postgres://nobody@127.0.0.1:1/none?connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	cfg := config.Config{Credits: config.Credits{ValuePaise: 100}, Worker: config.Worker{ReconciliationLookback: time.Hour, ReconciliationMaxIssues: 10}}
	if err := checkPilotBooks(context.Background(), pool, cfg); err == nil {
		t.Fatal("an unreachable database passed the books check")
	}
}
