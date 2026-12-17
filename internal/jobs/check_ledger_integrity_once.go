package jobs

import (
	"context"
	"log/slog"

	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
)

func checkLedgerIntegrityOnce(ctx context.Context, log *slog.Logger, ledger *ledgerservices.Ledger) {
	issues, err := ledger.CheckIntegrity(ctx)
	if err != nil {
		log.Error("ledger integrity check failed", "error", err)
		return
	}
	if len(issues) > 0 {
		// Must page a human once alerting exists.
		log.Error("ledger integrity issues", "count", len(issues), "issues", issues)
		return
	}
	log.Info("ledger integrity ok")
}
