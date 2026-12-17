package jobs

import (
	"context"
	"log/slog"
	"time"

	eventservices "github.com/Mobtale/mobtale-backend/internal/events/services"
)

func cleanUpEventsOnce(ctx context.Context, log *slog.Logger, events *eventservices.Events, retention time.Duration, batch int) {
	deleted, err := events.DeleteOldEvents(ctx, retention, batch)
	if err != nil {
		log.Error("event cleanup failed", "error", err, "deleted", deleted)
		return
	}
	log.Info("event cleanup done", "deleted", deleted)
}
