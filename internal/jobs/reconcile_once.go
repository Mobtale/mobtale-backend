package jobs

import (
	"context"
	"log/slog"
	"time"

	reconciliationservices "github.com/Mobtale/mobtale-backend/internal/reconciliation/services"
)

// reconcileOnce logs issues by record id only, never by user.
func reconcileOnce(ctx context.Context, log *slog.Logger, reconciliation *reconciliationservices.Reconciliation) {
	issues, err := reconciliation.Run(ctx, time.Now())
	if err != nil {
		log.Error("reconciliation failed", "error", err)
		return
	}
	if len(issues) > 0 {
		// Must page a human once alerting exists.
		log.Error("reconciliation issues", "count", len(issues), "issues", issues)
		return
	}
	log.Info("reconciliation ok")
}
