package jobs

import (
	"context"
	"log/slog"
	"time"

	decisioningservices "github.com/Mobtale/mobtale-backend/internal/decisioning/services"
)

// RunDecisionLogCleanup deletes ad requests older than retention that
// created no delivery, batch rows at a time, once at start and then every
// interval.
func RunDecisionLogCleanup(ctx context.Context, log *slog.Logger, decisioning *decisioningservices.Decisioning, interval, retention time.Duration, batch int) {
	cleanUpDecisionLogOnce(ctx, log, decisioning, retention, batch)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cleanUpDecisionLogOnce(ctx, log, decisioning, retention, batch)
		}
	}
}
