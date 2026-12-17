package jobs

import (
	"context"
	"log/slog"
	"time"

	decisioningservices "github.com/Mobtale/mobtale-backend/internal/decisioning/services"
)

func cleanUpDecisionLogOnce(ctx context.Context, log *slog.Logger, decisioning *decisioningservices.Decisioning, retention time.Duration, batch int) {
	deleted, err := decisioning.DeleteOldDecisions(ctx, retention, batch)
	if err != nil {
		log.Error("decision log cleanup failed", "error", err, "deleted", deleted)
		return
	}
	log.Info("decision log cleanup done", "deleted", deleted)
}
