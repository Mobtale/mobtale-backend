package app

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
)

// checkPilotBooks runs the worker's reconciliation and ledger integrity
// checks once, straight away, and fails on any issue. Reconciliation looks
// at every record in its lookback, not only the pilot's.
func checkPilotBooks(ctx context.Context, pool *pgxpool.Pool, cfg config.Config) error {
	issues, err := NewReconciliation(pool, cfg).Run(ctx, time.Now())
	if err != nil {
		return fmt.Errorf("reconciliation: %w", err)
	}
	if len(issues) > 0 {
		return fmt.Errorf("reconciliation found %d issues: %+v", len(issues), issues)
	}
	integrity, err := ledgerservices.NewLedger(pool).CheckIntegrity(ctx)
	if err != nil {
		return fmt.Errorf("ledger integrity: %w", err)
	}
	if len(integrity) > 0 {
		return fmt.Errorf("ledger integrity found %d issues: %+v", len(integrity), integrity)
	}
	return nil
}
