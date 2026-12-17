package jobs

import (
	"context"
	"log/slog"
	"time"

	reconciliationservices "github.com/Mobtale/mobtale-backend/internal/reconciliation/services"
)

// RunReconciliation checks engagements and redemptions against the ledger,
// once at start and then every interval.
func RunReconciliation(ctx context.Context, log *slog.Logger, reconciliation *reconciliationservices.Reconciliation, interval time.Duration) {
	reconcileOnce(ctx, log, reconciliation)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			reconcileOnce(ctx, log, reconciliation)
		}
	}
}
