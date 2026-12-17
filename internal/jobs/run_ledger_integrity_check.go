package jobs

import (
	"context"
	"log/slog"
	"time"

	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
)

func RunLedgerIntegrityCheck(ctx context.Context, log *slog.Logger, ledger *ledgerservices.Ledger, interval time.Duration) {
	checkLedgerIntegrityOnce(ctx, log, ledger)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			checkLedgerIntegrityOnce(ctx, log, ledger)
		}
	}
}
